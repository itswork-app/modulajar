import { FastifyInstance } from 'fastify';

export default async function documentsRoutes(fastify: FastifyInstance) {

    fastify.register(async (childServer) => {

        childServer.get('/:workspaceId/documents/:publicId/download', {
            preHandler: [fastify.workspaceGuard]
        }, async (request, reply) => {
            const { publicId } = request.params as { publicId: string };
            const workspaceId = request.workspaceId;

            if (!publicId) {
                return reply.code(400).send({ error: 'Missing publicId' });
            }

            // 1. Lookup document scoped to workspace — no cross-tenant leakage
            const result = await fastify.db.query(
                `SELECT d.id, d.workspace_id, d.status, dv.file_path AS gcs_path
                 FROM documents d
                 LEFT JOIN document_versions dv ON dv.document_id = d.id
                 WHERE d.workspace_id = $1 AND d.public_id = $2
                 ORDER BY dv.version DESC LIMIT 1`,
                [workspaceId, publicId]
            );

            if (result.rowCount === 0) {
                return reply.code(404).send({ error: 'Document not found' });
            }

            const doc = result.rows[0];

            // 2. Check status
            if (doc.status !== 'ready') {
                return reply.code(409).send({ error: 'Document not ready', status: doc.status });
            }

            // 3. Resolve the persisted artifact URI. Worker stores canonical gcs://bucket/object
            // URIs; passing the full URI as an object key would sign the wrong object.
            const configuredBucket = process.env.GCS_BUCKET?.trim();
            if (!configuredBucket) {
                fastify.log.error('GCS_BUCKET not configured');
                return reply.code(500).send({ error: 'Server configuration error' });
            }

            const artifactUri = typeof doc.gcs_path === 'string' ? doc.gcs_path.trim() : '';
            const match = /^gcs:\/\/([^/]+)\/(.+)$/.exec(artifactUri);
            if (!match) {
                fastify.log.error({ workspace_id: workspaceId, public_id: publicId }, 'Invalid artifact URI');
                return reply.code(409).send({ error: 'Document artifact is unavailable' });
            }

            const [, artifactBucket, objectPath] = match;
            if (artifactBucket !== configuredBucket || objectPath.split('/').some((segment: string) => !segment || segment === '.' || segment === '..')) {
                fastify.log.error({ workspace_id: workspaceId, public_id: publicId }, 'Artifact URI failed storage boundary validation');
                return reply.code(409).send({ error: 'Document artifact is unavailable' });
            }

            try {
                const url = await fastify.storage.generateSignedUrl(configuredBucket, objectPath);
                return {
                    download_url: url,
                    expires_in: 600
                };
            } catch (err) {
                fastify.log.error({ err }, 'Failed to generate signed URL');
                return reply.code(500).send({ error: 'Failed to generate download link' });
            }
        });

    }, { prefix: '/w' });

    fastify.log.info('Registered documents routes');
}

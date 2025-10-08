-- Create first tenant for testing
-- Run this with: psql -U root -d huduma -f scripts/create_first_tenant.sql
-- Or: docker exec -i postgres18 psql -U root -d huduma < scripts/create_first_tenant.sql

INSERT INTO
    tenants (
        id,
        name,
        slug,
        status,
        created_at,
        updated_at
    )
VALUES (
        gen_random_uuid (),
        'Acme Corporation',
        'acme',
        'active',
        NOW(),
        NOW()
    ) ON CONFLICT (slug) DO NOTHING RETURNING id,
    name,
    slug,
    status;

-- Show the created tenant
SELECT id, name, slug, status, created_at
FROM tenants
WHERE
    slug = 'acme';
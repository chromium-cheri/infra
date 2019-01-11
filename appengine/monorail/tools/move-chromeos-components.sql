-- As a manual step, efoo already created new components at the desired paths.
-- Instead of using these, move them out of the way.  We will delete them
-- through the UI later.  The ancestor component "Unused" does not need
-- to be defined as a component.

-- Check that we will be operating on 10 manually-created components.
SELECT * from ComponentDef
WHERE project_id = 16
AND path LIKE "Infra>ChromeOS>%";
-- Already confirmed in prod.

-- Check that we will be operating on 10 live components.
SELECT * from ComponentDef
WHERE project_id = 16
AND path LIKE "Infra>Client>ChromeOS>%";
-- Already confirmed in prod.


-- Move the manually-created components out of the way.
UPDATE ComponentDef
SET path = REPLACE(path, "Infra>ChromeOS>", "Unused>Infra>ChromeOS>")
WHERE project_id = 16
AND path LIKE "Infra>ChromeOS>%";

-- Move the live components to the desired path.
UPDATE ComponentDef
SET path = REPLACE(path, "Infra>Client>ChromeOS>", "Infra>ChromeOS>")
WHERE project_id = 16
AND path LIKE "Infra>Client>ChromeOS>%";


-- Check that everything turned out OK for 20 components.
SELECT * from ComponentDef
WHERE project_id = 16
AND path LIKE "%Infra>%ChromeOS>%";

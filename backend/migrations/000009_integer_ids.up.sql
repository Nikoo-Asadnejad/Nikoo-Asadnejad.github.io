-- Convert the UUID-era schema without deleting content, relationships or history.
-- Seed/system IDs are fixed; all other historical UUIDs are assigned unique integers.
-- A single sequence keeps identities globally unique, including polymorphic audit targets.
BEGIN;

LOCK TABLE skills, profiles, projects, articles, cheat_sheets, resumes, inquiries, profile_highlight_skills, project_skills, cheat_sheet_skills, resume_experiences, resume_education, resume_courses, resume_languages, resume_skill_groups, resume_skill_group_skills, resume_projects, inquiry_idempotency, notification_jobs, cache_invalidation_jobs, links, contacts, contact_links, profile_links, resume_link_refs, resume_contacts, roles, role_permissions, users, user_roles, auth_sessions, auth_refresh_tokens, admin_audit_events, assets, publishing_jobs IN ACCESS EXCLUSIVE MODE;

CREATE TEMP TABLE portfolio_integer_id_map (
    old_id uuid PRIMARY KEY,
    new_id integer NOT NULL UNIQUE CHECK (new_id > 0)
) ON COMMIT DROP;
INSERT INTO portfolio_integer_id_map (old_id, new_id) VALUES
    ('ac60c17c-79ca-5c22-b986-48210d787239', 1),
    ('e205c6a3-c293-5fec-8d83-a792cce5a6bb', 2),
    ('9f6f96f4-36d8-559a-84bc-cc170e1cde63', 3),
    ('88e74a29-f96a-5a2d-92f6-02298d6879fd', 4),
    ('f0ef3e14-5e79-5507-9338-31eebb7b0d94', 100),
    ('671e2a37-792b-54da-a588-89f32916d2b3', 101),
    ('e7f28b06-a916-5c19-8d14-a65db93e3cf8', 102),
    ('45721385-4e4b-53c0-944f-40680c689045', 103),
    ('816410d2-e27e-5c25-a603-6e0104a6d684', 104),
    ('9d00800c-a15d-59ac-8e10-2984aaf6e7d0', 105),
    ('0b40108f-e46b-5ceb-af48-622a7c425465', 106),
    ('b736490f-d31e-5b00-a70c-a1d792c30974', 107),
    ('a008eeac-9ace-5296-81f5-8632d7e55316', 108),
    ('5648c9c4-ddd1-5f49-802e-f96062ac16db', 109),
    ('dbcad709-78cc-5cde-af23-af7a98f139ee', 110),
    ('72aa1004-0efd-5249-ba40-833e13b83365', 111),
    ('e2855278-3216-52aa-b00c-749fc3014105', 112),
    ('554ebfbd-65ed-5c55-a8b9-92b65232ee68', 113),
    ('1a85d12b-247f-5dbd-9543-85eee2891b2b', 114),
    ('4a6a1b5e-85d6-551d-ae35-d2a886084778', 115),
    ('ee070191-f909-5be8-a82c-e4967cb451f0', 116),
    ('24f58deb-05c7-5459-a2f0-e86c86f2365c', 117),
    ('1c5edbcd-a15a-593f-a39d-3ad7dfeec57e', 118),
    ('28d27141-5d86-5eaa-84b8-eda1430152c9', 119),
    ('0ca5b41c-2f3b-53c8-8b71-1d7ec0a510cb', 120),
    ('a65c924b-b366-57a5-856c-524f38f63028', 121),
    ('59845cf5-ca2f-5488-ab13-490614953e0e', 122),
    ('c3ba866b-a380-574f-92f5-fca366988847', 123),
    ('8535cbef-1f80-5caf-9ac2-8423df0c4e69', 124),
    ('b0d80d56-1243-50ae-8c43-398cf41b5f79', 125),
    ('dbe7d802-0f75-525c-8883-ba4bf6ef76f1', 126),
    ('c5312885-bc19-5a6f-bb1c-468e7e80b59b', 127),
    ('9d308145-1e4f-5bbc-b2cd-4a7696a648bc', 128),
    ('9c25dea9-997e-564b-bf09-46457d54c8af', 129),
    ('ae52ab74-53e9-5d01-ba98-8d12ead8133b', 130),
    ('ab2b6e2a-183a-56ee-981c-b5d1e5e98d3a', 131),
    ('414c49a0-a276-5296-99f5-83499368a059', 132),
    ('397855a4-77b7-5657-b6eb-470f0317ee70', 133),
    ('e4812586-b4f5-5177-8017-acd23cc9b635', 134),
    ('49e7ebdb-eb74-5fa1-bad8-4ca2835bc375', 135),
    ('ed617b6b-4764-5337-8777-a0b27a560cfa', 136),
    ('94a8c229-90a8-58dd-a028-5a3bfc8e4e2a', 137),
    ('b9121a5b-5508-5756-8613-0a398367f85b', 138),
    ('bd8a496f-b5be-578a-ac57-48c5c5becaad', 139),
    ('94e5de3f-00eb-5a31-935d-b868199af155', 140),
    ('1a6c723a-8fff-5369-b8ef-ec1abcee6a83', 141),
    ('c71bc7ab-7cf1-58c9-b4ac-ced8d08ec35b', 142),
    ('deaef9a4-adc8-5204-a754-ac443ce5b79f', 143),
    ('cac337a5-c840-53f9-9d76-1e4306dd9dd7', 144),
    ('c88ee3d2-140f-5373-98e6-c386a3d2cb4a', 145),
    ('a9d460d5-ca4f-5e01-af5e-a252947efc0b', 146),
    ('4ade368e-19b3-561e-a8ff-1fb756d63b18', 147),
    ('1ccab96d-fd14-5d0e-806b-bc7a0de1c181', 148),
    ('3e643f4e-2a79-505a-aadc-a0dbdda9ffde', 149),
    ('cceb32ed-f73f-5771-9701-18160bf14744', 150),
    ('6d0e5e32-f629-53f7-8147-1f583c3abae2', 151),
    ('a7c8381b-6050-571e-b1f7-f4ce2644075e', 152),
    ('bfdbd12a-7407-5eb7-b79d-ef633effb480', 153),
    ('805fafa4-283d-5050-82f1-bd1864c69e22', 154),
    ('1c21cb91-381a-5d73-b90e-e9f9ab5d4789', 155),
    ('a1cffa54-1b37-5555-ac27-17398b3c2923', 156),
    ('eb6f1458-bd0f-5074-aebb-a8667a8166dd', 157),
    ('f2959604-8139-5cbf-a9b3-2bd3e4365301', 158),
    ('738ee065-a372-5546-acd5-6313c8950ea9', 159),
    ('dc833ad2-42f6-5cd7-aef7-1baee553e0e9', 160),
    ('5baf56d0-6f61-529b-b569-407d7452fdfd', 161),
    ('1a921dbe-feea-566f-88cc-4e9c8ad6e67f', 162),
    ('121297f4-5f3e-5577-a20f-4a9c83abfec1', 163),
    ('166d6704-2041-567a-8392-6598bb4b189b', 164),
    ('138bf835-7efa-564f-8746-70d6de494a20', 165),
    ('6605f52f-b88f-54c4-8bfc-a4efae046fa5', 166),
    ('2501323a-9cfb-52fa-b922-b0327749c364', 167),
    ('eeb85581-b63f-58e8-8a91-16210906916d', 168),
    ('bf85c163-3ccd-5174-84a4-de6850da9b16', 169),
    ('cda0683e-a258-5812-8dc4-35a73feebbae', 170),
    ('b8ed3dd7-67cf-5f48-90d8-3583dc81322b', 171),
    ('feb5b2fa-e11e-5cf8-8f4e-e1eb31bc950a', 172),
    ('985322e4-05b2-5d7e-8842-22f2dd275544', 173),
    ('ad111e4c-295a-5035-b687-ee89c57fa3c2', 174),
    ('57363a09-0ccf-553d-bd0d-c2a24b0c0c37', 175),
    ('b6636336-0b6b-5ca5-b779-07e3bac39023', 176),
    ('ce7954bc-912b-5f62-856e-4c16e40db722', 177),
    ('e5b8d0ec-6659-5052-bf80-d93e0cda7adf', 178),
    ('f00c30e1-5fae-52a0-ad72-373138137d20', 179),
    ('7dcceef1-328a-586a-88cc-7f2e381ce950', 180),
    ('943bf086-60e8-5fc7-b055-1a93a8e71110', 181),
    ('74d5c35c-6a9f-5d29-8cd6-41dab8b8505d', 182),
    ('1860ec57-f62c-5a20-a943-69208d6bf85b', 183),
    ('916a4749-f7a5-5131-8c4d-700497068886', 184),
    ('a21ce792-a2ae-5042-82a4-79f5b4800661', 185),
    ('f79dfc9f-cc8a-5bb0-86d9-2065779bf124', 186),
    ('ab825e53-05be-593f-a611-057d497ee7f0', 187),
    ('15f6d64d-d4b7-591a-b825-d5b961e83139', 188),
    ('4abd773f-0c52-5302-8deb-7c4f0c2282f8', 189),
    ('a80367de-5e35-5380-ad64-67b648f43781', 190),
    ('7ee1325d-5863-582c-8203-4ff1345bc619', 191),
    ('9ea80053-33d7-5507-9784-1aa5d42d8fe2', 192),
    ('3c95a1d4-a87d-5188-a0b8-91898b89e2e4', 193),
    ('42fd505e-c374-5674-8a15-8f2fce40eccc', 194),
    ('b118cdfd-40df-59e4-97fe-97b9986f1374', 195),
    ('90fb4fba-286f-50c2-bc92-15089d1219af', 196),
    ('0aa74fe8-d22d-5585-a35e-898ebdc65b21', 197),
    ('f6ef5d90-a96f-5307-afca-3840b80b5029', 198),
    ('5ff41fe9-6b14-5d1b-8905-4d2fa165c3b4', 199),
    ('2f6a8d23-6018-5582-adf1-be254809ddc4', 200),
    ('af9ce8c0-2aa9-55f4-8598-1f8c291dd425', 201),
    ('1ccefd53-2783-592e-a9cc-e86edb88c08d', 202),
    ('0edde488-c75e-50d0-8380-014a76c7ee91', 203),
    ('4f8d93de-6b49-5886-be8d-b0181582ee9d', 204),
    ('65a817a5-b9b4-539d-9c57-ce33728d594b', 205),
    ('aa30d7c0-ca25-580e-8d98-bd6d7725aeab', 206),
    ('d401306a-97d7-5251-829f-471140cf316a', 207),
    ('281adffc-7f40-5733-b50d-5be5103f8578', 208),
    ('3119e8ff-a435-5d1d-92aa-4ac5ccab4319', 209),
    ('2dbdc059-ce28-5543-896f-dd51d88ec1a0', 210),
    ('99ebe6ff-1e73-58d6-a652-229b9cb33fd7', 211),
    ('b1643352-d920-59ad-b85f-dc8e26196874', 212),
    ('ab1657f0-ad99-54ff-8206-3a341a3ec655', 213),
    ('4ada94af-a4b5-5130-8e45-a996842f2871', 214),
    ('96f94f75-7448-5435-b62a-d28b2da8cbc5', 215),
    ('fc79d9d3-e6cb-5e25-a8bb-7bb157872038', 216),
    ('a911c364-a317-5be6-ae3d-b0da9f45f690', 217),
    ('9836a9a7-81d6-5a7a-86f1-cede59c00d2a', 218),
    ('54206cc4-f378-5bde-9090-449b56800aff', 219),
    ('f1ff5903-c4e3-57b0-98cc-01f81c6c74a0', 220),
    ('01235237-050d-53f1-9507-d43b01bef183', 221),
    ('56522fea-ee0b-541f-abbe-595dad495381', 222),
    ('0798a52b-4436-528e-bf7e-08d48f7ec81b', 223),
    ('084a17c4-8d7d-588c-a4d5-ebf2fff12cad', 224),
    ('7d5421d7-121a-5458-8ebc-add00892be18', 225),
    ('309758a2-34b5-5363-b1ca-12fdd22ea42e', 226),
    ('0ce1efff-0026-5c78-9d52-2420217d9314', 227),
    ('28d33583-e920-5ced-bcdc-c5fbf150dc8b', 228),
    ('92985f09-5902-586a-a4c9-a4df04dbcbf9', 229),
    ('01777e37-a38f-5f82-8e1d-663bdc300b09', 230),
    ('944ceec6-71d1-54a6-a612-49573d7c81dc', 231),
    ('d2eaeb78-58e4-571e-b38e-b7976439a46b', 232),
    ('b6152160-ba9e-5c97-b99a-6261f9004b26', 233),
    ('fbe60423-00df-56c0-a2e6-0fe29d8b000d', 234),
    ('f34fab25-a378-504f-a381-00d76076f4ae', 235),
    ('6a0136e0-3135-5ffa-b3f0-24795bf015c3', 236),
    ('9710ee00-6850-51c2-96c4-a054bf823db5', 237),
    ('9efb3e37-3578-5638-8c2b-f1a7223977ee', 238),
    ('667abd95-cebc-54f0-b865-e96f3ea3d970', 239),
    ('51d32524-8d65-5d5f-8591-89caec0f64fe', 240),
    ('e762acbc-bff5-5d13-b1d5-64dac64da3cc', 241),
    ('42650ecf-9487-535d-8328-93b2e473cb5f', 242),
    ('0710bd34-ea14-5eda-8e5b-9077b9fbafd9', 243),
    ('51700801-787a-5072-a79e-656474cabeea', 244),
    ('fa30ec46-e21d-5485-801a-3a7fbaa1f4e3', 245),
    ('36a55b74-fc01-5128-9773-53b2678174c9', 246),
    ('fbc7872c-2412-5e2d-9920-58e2c1f20e6c', 247),
    ('f18e5df5-be41-5bd1-819b-2bd87dfa66e8', 248),
    ('06cf83f6-98de-54fb-80ca-2bc03ebe4fc8', 249),
    ('5ade8a19-a78b-5180-9bab-9ba962a55ea3', 250),
    ('b37d6f77-fd70-5548-a972-ab64fa0a738f', 251),
    ('50a09191-ece1-5369-ba67-9bf01d1fba8a', 252),
    ('1e8dbdd4-cc2d-5b0a-9381-c387bba635ad', 253),
    ('e9fe947f-d31f-557a-bf51-dfc2922b1270', 254),
    ('c5799efa-c759-5357-a366-429fd5a10f4e', 255),
    ('cae30be6-6b94-5187-99ac-df9841e3ef08', 256),
    ('be8e6e98-fce9-5cd0-83fa-96ed576b7fde', 257),
    ('9693850f-409a-5196-9224-f392b9d223d4', 258),
    ('2bdc9a85-d2a1-56b9-9bb2-876dd34b419c', 259),
    ('fad4b7ba-17e1-5254-87e2-638656818af4', 260),
    ('1daa5c8d-a0d6-5ee1-84fd-5a5e58acf91a', 261),
    ('027f762a-5da9-5966-b89b-e9d094f3b5c4', 262),
    ('6efeafd5-2c65-5b1e-8c59-f39a3aaebb72', 263),
    ('ba7db973-9f47-5cf1-9345-5431212a5073', 264),
    ('78c9db7d-650a-5978-b987-47bece149018', 265),
    ('a04dde5b-4ae0-5141-bb13-52a3c2241364', 266),
    ('55e6cc2d-e293-5a6a-8044-c589211bdd8b', 267),
    ('a5821f70-5e1f-557b-a11a-b5c88961a0f5', 268),
    ('923e74eb-30c5-513f-9cb7-39242b2253fe', 269),
    ('1c87aaba-c78b-5abb-addc-b73333b54677', 270),
    ('ce7512c2-890c-5459-836e-636856ddc2d8', 271),
    ('0f732790-8e6f-5aa8-9772-41d314fd51a2', 272),
    ('ce127159-18e5-544e-8881-da2f39b50c3e', 273),
    ('644dd192-dfa8-5b64-ae13-74e71d5727f0', 274),
    ('661988c7-6a8d-5e6d-99a6-aa281c881f32', 275),
    ('31988aec-2bc8-5f3c-b4ad-8f093409b724', 276),
    ('3da02b82-6f20-559d-b1cb-febbec6770b5', 277),
    ('017fdc0e-d7ac-5003-b009-148e6f0beecd', 278),
    ('062db7ea-128c-5852-92e1-1448905c44da', 279),
    ('98c7056d-2bd7-537f-89fa-d817083f66e8', 280),
    ('07c725c8-849f-5f61-bf62-7e49975215f0', 281),
    ('9a1219b2-2179-50e8-8aea-669f9c8e6e92', 282),
    ('efc47c2f-1fa7-591f-b11c-0bcf7682672f', 283),
    ('1eeb14df-9339-5d71-8d2e-abdb0319b3f4', 284),
    ('4f2e9f27-9374-53b6-87f4-5cc2724fc754', 285),
    ('8d865410-b156-5614-8348-c49a90847109', 286),
    ('88e05fa0-c1bd-51b5-bc9d-81b9f1b67d06', 287),
    ('8b6cebb7-c34f-5661-9474-d63693dd3d11', 288),
    ('934565cc-e54d-52d9-907d-b24c9b4a468a', 289),
    ('e966bdb9-509c-5d90-9489-cdad229c1db0', 290),
    ('09cb95da-e423-5531-80d6-b116fcfc1e3d', 291),
    ('6a64e78f-572c-5070-b100-9e1e0e156430', 292);

CREATE SEQUENCE portfolio_id_seq AS integer START WITH 1000;
INSERT INTO portfolio_integer_id_map (old_id, new_id)
SELECT existing.old_id, nextval('portfolio_id_seq')::integer
FROM (
    SELECT id AS old_id FROM skills
    UNION
    SELECT id AS old_id FROM profiles
    UNION
    SELECT id AS old_id FROM projects
    UNION
    SELECT id AS old_id FROM articles
    UNION
    SELECT id AS old_id FROM cheat_sheets
    UNION
    SELECT id AS old_id FROM resumes
    UNION
    SELECT id AS old_id FROM inquiries
    UNION
    SELECT owner_id AS old_id FROM profile_highlight_skills
    UNION
    SELECT skill_id AS old_id FROM profile_highlight_skills
    UNION
    SELECT owner_id AS old_id FROM project_skills
    UNION
    SELECT skill_id AS old_id FROM project_skills
    UNION
    SELECT owner_id AS old_id FROM cheat_sheet_skills
    UNION
    SELECT skill_id AS old_id FROM cheat_sheet_skills
    UNION
    SELECT id AS old_id FROM resume_experiences
    UNION
    SELECT resume_id AS old_id FROM resume_experiences
    UNION
    SELECT id AS old_id FROM resume_education
    UNION
    SELECT resume_id AS old_id FROM resume_education
    UNION
    SELECT id AS old_id FROM resume_courses
    UNION
    SELECT resume_id AS old_id FROM resume_courses
    UNION
    SELECT id AS old_id FROM resume_languages
    UNION
    SELECT resume_id AS old_id FROM resume_languages
    UNION
    SELECT id AS old_id FROM resume_skill_groups
    UNION
    SELECT resume_id AS old_id FROM resume_skill_groups
    UNION
    SELECT owner_id AS old_id FROM resume_skill_group_skills
    UNION
    SELECT skill_id AS old_id FROM resume_skill_group_skills
    UNION
    SELECT resume_id AS old_id FROM resume_projects
    UNION
    SELECT project_id AS old_id FROM resume_projects
    UNION
    SELECT inquiry_id AS old_id FROM inquiry_idempotency
    UNION
    SELECT id AS old_id FROM notification_jobs
    UNION
    SELECT inquiry_id AS old_id FROM notification_jobs
    UNION
    SELECT id AS old_id FROM cache_invalidation_jobs
    UNION
    SELECT id AS old_id FROM links
    UNION
    SELECT id AS old_id FROM contacts
    UNION
    SELECT owner_id AS old_id FROM contact_links
    UNION
    SELECT target_id AS old_id FROM contact_links
    UNION
    SELECT owner_id AS old_id FROM profile_links
    UNION
    SELECT target_id AS old_id FROM profile_links
    UNION
    SELECT owner_id AS old_id FROM resume_link_refs
    UNION
    SELECT target_id AS old_id FROM resume_link_refs
    UNION
    SELECT owner_id AS old_id FROM resume_contacts
    UNION
    SELECT target_id AS old_id FROM resume_contacts
    UNION
    SELECT id AS old_id FROM roles
    UNION
    SELECT role_id AS old_id FROM role_permissions
    UNION
    SELECT id AS old_id FROM users
    UNION
    SELECT user_id AS old_id FROM user_roles
    UNION
    SELECT role_id AS old_id FROM user_roles
    UNION
    SELECT id AS old_id FROM auth_sessions
    UNION
    SELECT user_id AS old_id FROM auth_sessions
    UNION
    SELECT session_id AS old_id FROM auth_refresh_tokens
    UNION
    SELECT id AS old_id FROM admin_audit_events
    UNION
    SELECT actor_id AS old_id FROM admin_audit_events
    UNION
    SELECT target_id AS old_id FROM admin_audit_events
    UNION
    SELECT id AS old_id FROM assets
    UNION
    SELECT id AS old_id FROM publishing_jobs
    UNION
    SELECT generation AS old_id FROM publishing_jobs
) existing
WHERE existing.old_id IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM portfolio_integer_id_map m WHERE m.old_id = existing.old_id)
ORDER BY existing.old_id;

-- Capture the existing FK definitions (including delete actions and names).
CREATE TEMP TABLE portfolio_integer_fks ON COMMIT DROP AS
SELECT conrelid AS table_oid, conname, pg_get_constraintdef(oid) AS definition
FROM pg_constraint
WHERE contype = 'f' AND conrelid = ANY (ARRAY['skills'::regclass, 'profiles'::regclass, 'projects'::regclass, 'articles'::regclass, 'cheat_sheets'::regclass, 'resumes'::regclass, 'inquiries'::regclass, 'profile_highlight_skills'::regclass, 'project_skills'::regclass, 'cheat_sheet_skills'::regclass, 'resume_experiences'::regclass, 'resume_education'::regclass, 'resume_courses'::regclass, 'resume_languages'::regclass, 'resume_skill_groups'::regclass, 'resume_skill_group_skills'::regclass, 'resume_projects'::regclass, 'inquiry_idempotency'::regclass, 'notification_jobs'::regclass, 'cache_invalidation_jobs'::regclass, 'links'::regclass, 'contacts'::regclass, 'contact_links'::regclass, 'profile_links'::regclass, 'resume_link_refs'::regclass, 'resume_contacts'::regclass, 'roles'::regclass, 'role_permissions'::regclass, 'users'::regclass, 'user_roles'::regclass, 'auth_sessions'::regclass, 'auth_refresh_tokens'::regclass, 'admin_audit_events'::regclass, 'assets'::regclass, 'publishing_jobs'::regclass]);

DO $drop_fks$
DECLARE fk record;
BEGIN
    FOR fk IN SELECT * FROM portfolio_integer_fks LOOP
        EXECUTE format('ALTER TABLE %s DROP CONSTRAINT %I', fk.table_oid::regclass, fk.conname);
    END LOOP;
END;
$drop_fks$;

CREATE FUNCTION pg_temp.portfolio_integer_id(old uuid) RETURNS integer
LANGUAGE sql STABLE STRICT AS $map$
    SELECT new_id FROM pg_temp.portfolio_integer_id_map WHERE old_id = old;
$map$;

ALTER TABLE skills
    ALTER COLUMN id TYPE integer USING pg_temp.portfolio_integer_id(id);
ALTER TABLE profiles
    ALTER COLUMN id TYPE integer USING pg_temp.portfolio_integer_id(id);
ALTER TABLE projects
    ALTER COLUMN id TYPE integer USING pg_temp.portfolio_integer_id(id);
ALTER TABLE articles
    ALTER COLUMN id TYPE integer USING pg_temp.portfolio_integer_id(id);
ALTER TABLE cheat_sheets
    ALTER COLUMN id TYPE integer USING pg_temp.portfolio_integer_id(id);
ALTER TABLE resumes
    ALTER COLUMN id TYPE integer USING pg_temp.portfolio_integer_id(id);
ALTER TABLE inquiries
    ALTER COLUMN id TYPE integer USING pg_temp.portfolio_integer_id(id);
ALTER TABLE profile_highlight_skills
    ALTER COLUMN owner_id TYPE integer USING pg_temp.portfolio_integer_id(owner_id),
    ALTER COLUMN skill_id TYPE integer USING pg_temp.portfolio_integer_id(skill_id);
ALTER TABLE project_skills
    ALTER COLUMN owner_id TYPE integer USING pg_temp.portfolio_integer_id(owner_id),
    ALTER COLUMN skill_id TYPE integer USING pg_temp.portfolio_integer_id(skill_id);
ALTER TABLE cheat_sheet_skills
    ALTER COLUMN owner_id TYPE integer USING pg_temp.portfolio_integer_id(owner_id),
    ALTER COLUMN skill_id TYPE integer USING pg_temp.portfolio_integer_id(skill_id);
ALTER TABLE resume_experiences
    ALTER COLUMN id TYPE integer USING pg_temp.portfolio_integer_id(id),
    ALTER COLUMN resume_id TYPE integer USING pg_temp.portfolio_integer_id(resume_id);
ALTER TABLE resume_education
    ALTER COLUMN id TYPE integer USING pg_temp.portfolio_integer_id(id),
    ALTER COLUMN resume_id TYPE integer USING pg_temp.portfolio_integer_id(resume_id);
ALTER TABLE resume_courses
    ALTER COLUMN id TYPE integer USING pg_temp.portfolio_integer_id(id),
    ALTER COLUMN resume_id TYPE integer USING pg_temp.portfolio_integer_id(resume_id);
ALTER TABLE resume_languages
    ALTER COLUMN id TYPE integer USING pg_temp.portfolio_integer_id(id),
    ALTER COLUMN resume_id TYPE integer USING pg_temp.portfolio_integer_id(resume_id);
ALTER TABLE resume_skill_groups
    ALTER COLUMN id TYPE integer USING pg_temp.portfolio_integer_id(id),
    ALTER COLUMN resume_id TYPE integer USING pg_temp.portfolio_integer_id(resume_id);
ALTER TABLE resume_skill_group_skills
    ALTER COLUMN owner_id TYPE integer USING pg_temp.portfolio_integer_id(owner_id),
    ALTER COLUMN skill_id TYPE integer USING pg_temp.portfolio_integer_id(skill_id);
ALTER TABLE resume_projects
    ALTER COLUMN resume_id TYPE integer USING pg_temp.portfolio_integer_id(resume_id),
    ALTER COLUMN project_id TYPE integer USING pg_temp.portfolio_integer_id(project_id);
ALTER TABLE inquiry_idempotency
    ALTER COLUMN inquiry_id TYPE integer USING pg_temp.portfolio_integer_id(inquiry_id);
ALTER TABLE notification_jobs
    ALTER COLUMN id TYPE integer USING pg_temp.portfolio_integer_id(id),
    ALTER COLUMN inquiry_id TYPE integer USING pg_temp.portfolio_integer_id(inquiry_id);
ALTER TABLE cache_invalidation_jobs
    ALTER COLUMN id TYPE integer USING pg_temp.portfolio_integer_id(id);
ALTER TABLE links
    ALTER COLUMN id TYPE integer USING pg_temp.portfolio_integer_id(id);
ALTER TABLE contacts
    ALTER COLUMN id TYPE integer USING pg_temp.portfolio_integer_id(id);
ALTER TABLE contact_links
    ALTER COLUMN owner_id TYPE integer USING pg_temp.portfolio_integer_id(owner_id),
    ALTER COLUMN target_id TYPE integer USING pg_temp.portfolio_integer_id(target_id);
ALTER TABLE profile_links
    ALTER COLUMN owner_id TYPE integer USING pg_temp.portfolio_integer_id(owner_id),
    ALTER COLUMN target_id TYPE integer USING pg_temp.portfolio_integer_id(target_id);
ALTER TABLE resume_link_refs
    ALTER COLUMN owner_id TYPE integer USING pg_temp.portfolio_integer_id(owner_id),
    ALTER COLUMN target_id TYPE integer USING pg_temp.portfolio_integer_id(target_id);
ALTER TABLE resume_contacts
    ALTER COLUMN owner_id TYPE integer USING pg_temp.portfolio_integer_id(owner_id),
    ALTER COLUMN target_id TYPE integer USING pg_temp.portfolio_integer_id(target_id);
ALTER TABLE roles
    ALTER COLUMN id TYPE integer USING pg_temp.portfolio_integer_id(id);
ALTER TABLE role_permissions
    ALTER COLUMN role_id TYPE integer USING pg_temp.portfolio_integer_id(role_id);
ALTER TABLE users
    ALTER COLUMN id TYPE integer USING pg_temp.portfolio_integer_id(id);
ALTER TABLE user_roles
    ALTER COLUMN user_id TYPE integer USING pg_temp.portfolio_integer_id(user_id),
    ALTER COLUMN role_id TYPE integer USING pg_temp.portfolio_integer_id(role_id);
ALTER TABLE auth_sessions
    ALTER COLUMN id TYPE integer USING pg_temp.portfolio_integer_id(id),
    ALTER COLUMN user_id TYPE integer USING pg_temp.portfolio_integer_id(user_id);
ALTER TABLE auth_refresh_tokens
    ALTER COLUMN session_id TYPE integer USING pg_temp.portfolio_integer_id(session_id);
ALTER TABLE admin_audit_events
    ALTER COLUMN id TYPE integer USING pg_temp.portfolio_integer_id(id),
    ALTER COLUMN actor_id TYPE integer USING pg_temp.portfolio_integer_id(actor_id),
    ALTER COLUMN target_id TYPE integer USING pg_temp.portfolio_integer_id(target_id);
ALTER TABLE assets
    ALTER COLUMN id TYPE integer USING pg_temp.portfolio_integer_id(id);
ALTER TABLE publishing_jobs
    ALTER COLUMN id TYPE integer USING pg_temp.portfolio_integer_id(id),
    ALTER COLUMN generation TYPE integer USING pg_temp.portfolio_integer_id(generation);

DO $restore_fks$
DECLARE fk record;
BEGIN
    FOR fk IN SELECT * FROM portfolio_integer_fks LOOP
        EXECUTE format('ALTER TABLE %s ADD CONSTRAINT %I %s', fk.table_oid::regclass, fk.conname, fk.definition);
    END LOOP;
END;
$restore_fks$;

-- Both application allocations and direct inserts use the same sequence.
ALTER TABLE skills ALTER COLUMN id SET DEFAULT nextval('portfolio_id_seq');
ALTER TABLE profiles ALTER COLUMN id SET DEFAULT nextval('portfolio_id_seq');
ALTER TABLE projects ALTER COLUMN id SET DEFAULT nextval('portfolio_id_seq');
ALTER TABLE articles ALTER COLUMN id SET DEFAULT nextval('portfolio_id_seq');
ALTER TABLE cheat_sheets ALTER COLUMN id SET DEFAULT nextval('portfolio_id_seq');
ALTER TABLE resumes ALTER COLUMN id SET DEFAULT nextval('portfolio_id_seq');
ALTER TABLE inquiries ALTER COLUMN id SET DEFAULT nextval('portfolio_id_seq');
ALTER TABLE resume_experiences ALTER COLUMN id SET DEFAULT nextval('portfolio_id_seq');
ALTER TABLE resume_education ALTER COLUMN id SET DEFAULT nextval('portfolio_id_seq');
ALTER TABLE resume_courses ALTER COLUMN id SET DEFAULT nextval('portfolio_id_seq');
ALTER TABLE resume_languages ALTER COLUMN id SET DEFAULT nextval('portfolio_id_seq');
ALTER TABLE resume_skill_groups ALTER COLUMN id SET DEFAULT nextval('portfolio_id_seq');
ALTER TABLE notification_jobs ALTER COLUMN id SET DEFAULT nextval('portfolio_id_seq');
ALTER TABLE cache_invalidation_jobs ALTER COLUMN id SET DEFAULT nextval('portfolio_id_seq');
ALTER TABLE links ALTER COLUMN id SET DEFAULT nextval('portfolio_id_seq');
ALTER TABLE contacts ALTER COLUMN id SET DEFAULT nextval('portfolio_id_seq');
ALTER TABLE roles ALTER COLUMN id SET DEFAULT nextval('portfolio_id_seq');
ALTER TABLE users ALTER COLUMN id SET DEFAULT nextval('portfolio_id_seq');
ALTER TABLE auth_sessions ALTER COLUMN id SET DEFAULT nextval('portfolio_id_seq');
ALTER TABLE admin_audit_events ALTER COLUMN id SET DEFAULT nextval('portfolio_id_seq');
ALTER TABLE assets ALTER COLUMN id SET DEFAULT nextval('portfolio_id_seq');
ALTER TABLE publishing_jobs ALTER COLUMN id SET DEFAULT nextval('portfolio_id_seq');

DROP FUNCTION pg_temp.portfolio_integer_id(uuid);
-- Existing signed access tokens have UUID subjects; clients must refresh/sign in.
-- Refresh token hashes and text idempotency keys intentionally stay unchanged.
INSERT INTO cache_invalidation_jobs (attempts, available_at, last_error)
VALUES (0, now(), '');
COMMIT;

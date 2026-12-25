-- Initial portfolio data, frozen from seed/content.json and the CV preview.
-- Seed empty aggregate tables only. Existing roots and their children are never changed.
-- Use stable IDs; when a related table already contains custom data, only link
-- targets with the matching seed ID. All writes are atomic.
DO $portfolio_seed$
DECLARE
    changed boolean := false;
BEGIN
    LOCK TABLE links, contacts, skills, projects, articles, cheat_sheets, profiles, resumes
        IN SHARE ROW EXCLUSIVE MODE;
    IF NOT EXISTS (SELECT 1 FROM links) THEN
        INSERT INTO links (id, version, created_at, updated_at, title, url, icon_key, logo_url) VALUES
            ('8b6cebb7-c34f-5661-9474-d63693dd3d11', 1, now(), now(), 'GitHub', 'https://github.com/Nikoo-Asadnejad', 'github', ''),
            ('934565cc-e54d-52d9-907d-b24c9b4a468a', 1, now(), now(), 'LinkedIn', 'https://linkedin.com/in/nikoo-asadnejad-84611b180/', 'linkedin', ''),
            ('e966bdb9-509c-5d90-9489-cdad229c1db0', 1, now(), now(), 'Medium', 'https://medium.com/@nikoo.asadnejad.work', 'medium', ''),
            ('09cb95da-e423-5531-80d6-b116fcfc1e3d', 1, now(), now(), 'Portfolio', 'https://nikoo-asadnejad.github.io', 'globe', '');
        changed := true;
    END IF;

    IF NOT EXISTS (SELECT 1 FROM skills) THEN
        INSERT INTO skills (id, version, created_at, updated_at, name, icon_key, level, normalized_name) VALUES
            ('cceb32ed-f73f-5771-9701-18160bf14744', 1, now(), now(), 'Python', 'python', NULL, 'python'),
            ('6d0e5e32-f629-53f7-8147-1f583c3abae2', 1, now(), now(), 'FastAPI', '', NULL, 'fastapi'),
            ('a7c8381b-6050-571e-b1f7-f4ce2644075e', 1, now(), now(), 'LangChain', 'langchain', NULL, 'langchain'),
            ('bfdbd12a-7407-5eb7-b79d-ef633effb480', 1, now(), now(), 'Ollama', '', NULL, 'ollama'),
            ('805fafa4-283d-5050-82f1-bd1864c69e22', 1, now(), now(), 'Qwen', '', NULL, 'qwen'),
            ('1c21cb91-381a-5d73-b90e-e9f9ab5d4789', 1, now(), now(), 'RAG', '', NULL, 'rag'),
            ('a1cffa54-1b37-5555-ac27-17398b3c2923', 1, now(), now(), 'Qdrant', '', NULL, 'qdrant'),
            ('eb6f1458-bd0f-5074-aebb-a8667a8166dd', 1, now(), now(), 'PostgreSQL', '', NULL, 'postgresql'),
            ('f2959604-8139-5cbf-a9b3-2bd3e4365301', 1, now(), now(), 'BM25', '', NULL, 'bm25'),
            ('738ee065-a372-5546-acd5-6313c8950ea9', 1, now(), now(), 'RRF', '', NULL, 'rrf'),
            ('dc833ad2-42f6-5cd7-aef7-1baee553e0e9', 1, now(), now(), 'Evaluation', '', NULL, 'evaluation'),
            ('5baf56d0-6f61-529b-b569-407d7452fdfd', 1, now(), now(), 'Bi-encoder', '', NULL, 'bi-encoder'),
            ('1a921dbe-feea-566f-88cc-4e9c8ad6e67f', 1, now(), now(), 'Cross-encoder', '', NULL, 'cross-encoder'),
            ('121297f4-5f3e-5577-a20f-4a9c83abfec1', 1, now(), now(), 'Reranking', '', NULL, 'reranking'),
            ('166d6704-2041-567a-8392-6598bb4b189b', 1, now(), now(), 'RAG Pipeline', '', NULL, 'rag pipeline'),
            ('138bf835-7efa-564f-8746-70d6de494a20', 1, now(), now(), 'Dense Vectors', '', NULL, 'dense vectors'),
            ('6605f52f-b88f-54c4-8bfc-a4efae046fa5', 1, now(), now(), 'Sparse Vectors', '', NULL, 'sparse vectors'),
            ('2501323a-9cfb-52fa-b922-b0327749c364', 1, now(), now(), 'LangGraph', 'langgraph', NULL, 'langgraph'),
            ('eeb85581-b63f-58e8-8a91-16210906916d', 1, now(), now(), 'OpenHands', '', NULL, 'openhands'),
            ('bf85c163-3ccd-5174-84a4-de6850da9b16', 1, now(), now(), 'ACP', '', NULL, 'acp'),
            ('cda0683e-a258-5812-8dc4-35a73feebbae', 1, now(), now(), 'Docker', 'docker', NULL, 'docker'),
            ('b8ed3dd7-67cf-5f48-90d8-3583dc81322b', 1, now(), now(), 'Codex', '', NULL, 'codex'),
            ('feb5b2fa-e11e-5cf8-8f4e-e1eb31bc950a', 1, now(), now(), 'Pydantic', '', NULL, 'pydantic'),
            ('985322e4-05b2-5d7e-8842-22f2dd275544', 1, now(), now(), 'Gitleaks', '', NULL, 'gitleaks'),
            ('ad111e4c-295a-5035-b687-ee89c57fa3c2', 1, now(), now(), 'C#', 'csharp', NULL, 'c#'),
            ('57363a09-0ccf-553d-bd0d-c2a24b0c0c37', 1, now(), now(), '.NET', 'dotnet', NULL, '.net'),
            ('b6636336-0b6b-5ca5-b779-07e3bac39023', 1, now(), now(), 'RabbitMQ', 'rabbitmq', NULL, 'rabbitmq'),
            ('ce7954bc-912b-5f62-856e-4c16e40db722', 1, now(), now(), 'Microservices', '', NULL, 'microservices'),
            ('e5b8d0ec-6659-5052-bf80-d93e0cda7adf', 1, now(), now(), '.NET 10', '', NULL, '.net 10'),
            ('f00c30e1-5fae-52a0-ad72-373138137d20', 1, now(), now(), 'Concurrency', '', NULL, 'concurrency'),
            ('7dcceef1-328a-586a-88cc-7f2e381ce950', 1, now(), now(), 'TPL Dataflow', '', NULL, 'tpl dataflow'),
            ('943bf086-60e8-5fc7-b055-1a93a8e71110', 1, now(), now(), 'Channels', '', NULL, 'channels'),
            ('74d5c35c-6a9f-5d29-8cd6-41dab8b8505d', 1, now(), now(), 'SemaphoreSlim', '', NULL, 'semaphoreslim'),
            ('1860ec57-f62c-5a20-a943-69208d6bf85b', 1, now(), now(), 'OpenTelemetry', '', NULL, 'opentelemetry'),
            ('916a4749-f7a5-5131-8c4d-700497068886', 1, now(), now(), 'Observability', '', NULL, 'observability'),
            ('a21ce792-a2ae-5042-82a4-79f5b4800661', 1, now(), now(), 'LCEL', '', NULL, 'lcel'),
            ('f79dfc9f-cc8a-5bb0-86d9-2065779bf124', 1, now(), now(), 'Agentic AI', '', NULL, 'agentic ai'),
            ('ab825e53-05be-593f-a611-057d497ee7f0', 1, now(), now(), 'Bash', '', NULL, 'bash'),
            ('15f6d64d-d4b7-591a-b825-d5b961e83139', 1, now(), now(), 'Linux', 'linux', NULL, 'linux'),
            ('4abd773f-0c52-5302-8deb-7c4f0c2282f8', 1, now(), now(), 'Automation', '', NULL, 'automation'),
            ('a80367de-5e35-5380-ad64-67b648f43781', 1, now(), now(), 'Kibana', '', NULL, 'kibana'),
            ('7ee1325d-5863-582c-8203-4ff1345bc619', 1, now(), now(), 'OpenAPI', '', NULL, 'openapi'),
            ('9ea80053-33d7-5507-9784-1aa5d42d8fe2', 1, now(), now(), 'MCP', '', NULL, 'mcp'),
            ('3c95a1d4-a87d-5188-a0b8-91898b89e2e4', 1, now(), now(), 'FastMCP', '', NULL, 'fastmcp'),
            ('42fd505e-c374-5674-8a15-8f2fce40eccc', 1, now(), now(), 'HTTPX', '', NULL, 'httpx'),
            ('b118cdfd-40df-59e4-97fe-97b9986f1374', 1, now(), now(), 'AI', '', NULL, 'ai'),
            ('90fb4fba-286f-50c2-bc92-15089d1219af', 1, now(), now(), 'Code Review', '', NULL, 'code review'),
            ('0aa74fe8-d22d-5585-a35e-898ebdc65b21', 1, now(), now(), 'Kubernetes', 'kubernetes', NULL, 'kubernetes'),
            ('f6ef5d90-a96f-5307-afca-3840b80b5029', 1, now(), now(), 'Graceful Shutdown', '', NULL, 'graceful shutdown'),
            ('5ff41fe9-6b14-5d1b-8905-4d2fa165c3b4', 1, now(), now(), 'DDD', '', NULL, 'ddd'),
            ('2f6a8d23-6018-5582-adf1-be254809ddc4', 1, now(), now(), 'CQRS', '', NULL, 'cqrs'),
            ('af9ce8c0-2aa9-55f4-8598-1f8c291dd425', 1, now(), now(), 'Shell', '', NULL, 'shell'),
            ('1ccefd53-2783-592e-a9cc-e86edb88c08d', 1, now(), now(), 'System Administration', '', NULL, 'system administration'),
            ('0edde488-c75e-50d0-8380-014a76c7ee91', 1, now(), now(), 'LPIC', '', NULL, 'lpic'),
            ('4f8d93de-6b49-5886-be8d-b0181582ee9d', 1, now(), now(), 'Design Patterns', '', NULL, 'design patterns'),
            ('65a817a5-b9b4-539d-9c57-ce33728d594b', 1, now(), now(), 'OOP', '', NULL, 'oop'),
            ('aa30d7c0-ca25-580e-8d98-bd6d7725aeab', 1, now(), now(), 'Scripting', '', NULL, 'scripting'),
            ('d401306a-97d7-5251-829f-471140cf316a', 1, now(), now(), 'NFS', '', NULL, 'nfs'),
            ('281adffc-7f40-5733-b50d-5be5103f8578', 1, now(), now(), 'SQL Server', 'sqlserver', NULL, 'sql server'),
            ('3119e8ff-a435-5d1d-92aa-4ac5ccab4319', 1, now(), now(), 'Entity Framework', 'entityframework', NULL, 'entity framework'),
            ('2dbdc059-ce28-5543-896f-dd51d88ec1a0', 1, now(), now(), 'Redis', 'redis', NULL, 'redis'),
            ('99ebe6ff-1e73-58d6-a652-229b9cb33fd7', 1, now(), now(), 'MongoDB', 'mongodb', NULL, 'mongodb'),
            ('b1643352-d920-59ad-b85f-dc8e26196874', 1, now(), now(), 'Elasticsearch', 'elasticsearch', NULL, 'elasticsearch'),
            ('ab1657f0-ad99-54ff-8206-3a341a3ec655', 1, now(), now(), 'Go', 'go', 'Foundational', 'go'),
            ('4ada94af-a4b5-5130-8e45-a996842f2871', 1, now(), now(), 'Git', 'git', NULL, 'git'),
            ('96f94f75-7448-5435-b62a-d28b2da8cbc5', 1, now(), now(), 'JavaScript', 'javascript', 'Foundational', 'javascript'),
            ('fc79d9d3-e6cb-5e25-a8bb-7bb157872038', 1, now(), now(), 'SQL', '', NULL, 'sql'),
            ('a911c364-a317-5be6-ae3d-b0da9f45f690', 1, now(), now(), 'Bash scripting', '', NULL, 'bash scripting'),
            ('9836a9a7-81d6-5a7a-86f1-cede59c00d2a', 1, now(), now(), 'Software engineering', '', NULL, 'software engineering'),
            ('54206cc4-f378-5bde-9090-449b56800aff', 1, now(), now(), 'system design', '', NULL, 'system design'),
            ('f1ff5903-c4e3-57b0-98cc-01f81c6c74a0', 1, now(), now(), 'software architecture', '', NULL, 'software architecture'),
            ('01235237-050d-53f1-9507-d43b01bef183', 1, now(), now(), 'distributed systems', '', NULL, 'distributed systems'),
            ('56522fea-ee0b-541f-abbe-595dad495381', 1, now(), now(), 'event-driven architecture', '', NULL, 'event-driven architecture'),
            ('0798a52b-4436-528e-bf7e-08d48f7ec81b', 1, now(), now(), 'event sourcing', '', NULL, 'event sourcing'),
            ('084a17c4-8d7d-588c-a4d5-ebf2fff12cad', 1, now(), now(), 'clean architecture', '', NULL, 'clean architecture'),
            ('7d5421d7-121a-5458-8ebc-add00892be18', 1, now(), now(), 'modular monolith', '', NULL, 'modular monolith'),
            ('309758a2-34b5-5363-b1ca-12fdd22ea42e', 1, now(), now(), 'SOA', '', NULL, 'soa'),
            ('0ce1efff-0026-5c78-9d52-2420217d9314', 1, now(), now(), 'SOLID', '', NULL, 'solid'),
            ('28d33583-e920-5ced-bcdc-c5fbf150dc8b', 1, now(), now(), 'ASP.NET Core', '', NULL, 'asp.net core'),
            ('92985f09-5902-586a-a4c9-a4df04dbcbf9', 1, now(), now(), 'REST APIs', '', NULL, 'rest apis'),
            ('01777e37-a38f-5f82-8e1d-663bdc300b09', 1, now(), now(), 'gRPC', '', NULL, 'grpc'),
            ('944ceec6-71d1-54a6-a612-49573d7c81dc', 1, now(), now(), 'SignalR', '', NULL, 'signalr'),
            ('d2eaeb78-58e4-571e-b38e-b7976439a46b', 1, now(), now(), 'YARP', '', NULL, 'yarp'),
            ('b6152160-ba9e-5c97-b99a-6261f9004b26', 1, now(), now(), 'Ocelot', '', NULL, 'ocelot'),
            ('fbe60423-00df-56c0-a2e6-0fe29d8b000d', 1, now(), now(), 'MVC', '', NULL, 'mvc'),
            ('f34fab25-a378-504f-a381-00d76076f4ae', 1, now(), now(), 'WCF', '', NULL, 'wcf'),
            ('6a0136e0-3135-5ffa-b3f0-24795bf015c3', 1, now(), now(), 'GraphQL', '', NULL, 'graphql'),
            ('9710ee00-6850-51c2-96c4-a054bf823db5', 1, now(), now(), 'Quartz', '', NULL, 'quartz'),
            ('9efb3e37-3578-5638-8c2b-f1a7223977ee', 1, now(), now(), 'asynchronous programming', '', NULL, 'asynchronous programming'),
            ('667abd95-cebc-54f0-b865-e96f3ea3d970', 1, now(), now(), 'Large Language Models (LLMs)', '', NULL, 'large language models (llms)'),
            ('51d32524-8d65-5d5f-8591-89caec0f64fe', 1, now(), now(), 'AI agents', '', NULL, 'ai agents'),
            ('e762acbc-bff5-5d13-b1d5-64dac64da3cc', 1, now(), now(), 'AI automation', '', NULL, 'ai automation'),
            ('42650ecf-9487-535d-8328-93b2e473cb5f', 1, now(), now(), 'agentic workflows', '', NULL, 'agentic workflows'),
            ('0710bd34-ea14-5eda-8e5b-9077b9fbafd9', 1, now(), now(), 'AI agent skills', '', NULL, 'ai agent skills'),
            ('51700801-787a-5072-a79e-656474cabeea', 1, now(), now(), 'hybrid retrieval', '', NULL, 'hybrid retrieval'),
            ('fa30ec46-e21d-5485-801a-3a7fbaa1f4e3', 1, now(), now(), 'RAG evaluation', '', NULL, 'rag evaluation'),
            ('36a55b74-fc01-5128-9773-53b2678174c9', 1, now(), now(), 'Claude Code', '', NULL, 'claude code'),
            ('fbc7872c-2412-5e2d-9920-58e2c1f20e6c', 1, now(), now(), 'Cursor', '', NULL, 'cursor'),
            ('f18e5df5-be41-5bd1-819b-2bd87dfa66e8', 1, now(), now(), 'ELK Stack', '', NULL, 'elk stack'),
            ('06cf83f6-98de-54fb-80ca-2bc03ebe4fc8', 1, now(), now(), 'Grafana', '', NULL, 'grafana'),
            ('5ade8a19-a78b-5180-9bab-9ba962a55ea3', 1, now(), now(), 'Prometheus', '', NULL, 'prometheus'),
            ('b37d6f77-fd70-5548-a972-ab64fa0a738f', 1, now(), now(), 'Seq', '', NULL, 'seq'),
            ('50a09191-ece1-5369-ba67-9bf01d1fba8a', 1, now(), now(), 'distributed tracing', '', NULL, 'distributed tracing'),
            ('1e8dbdd4-cc2d-5b0a-9381-c387bba635ad', 1, now(), now(), 'health checks', '', NULL, 'health checks'),
            ('e9fe947f-d31f-557a-bf51-dfc2922b1270', 1, now(), now(), 'performance optimization', '', NULL, 'performance optimization'),
            ('c5799efa-c759-5357-a366-429fd5a10f4e', 1, now(), now(), 'CI/CD (continuous integration and continuous delivery)', '', NULL, 'ci/cd (continuous integration and continuous delivery)'),
            ('cae30be6-6b94-5187-99ac-df9841e3ef08', 1, now(), now(), 'xUnit', '', NULL, 'xunit'),
            ('be8e6e98-fce9-5cd0-83fa-96ed576b7fde', 1, now(), now(), 'unit testing', '', NULL, 'unit testing'),
            ('9693850f-409a-5196-9224-f392b9d223d4', 1, now(), now(), 'architectural testing', '', NULL, 'architectural testing'),
            ('2bdc9a85-d2a1-56b9-9bb2-876dd34b419c', 1, now(), now(), 'TDD', '', NULL, 'tdd'),
            ('fad4b7ba-17e1-5254-87e2-638656818af4', 1, now(), now(), 'HTML', '', NULL, 'html'),
            ('1daa5c8d-a0d6-5ee1-84fd-5a5e58acf91a', 1, now(), now(), 'CSS', '', NULL, 'css');
        changed := true;
    END IF;

    IF NOT EXISTS (SELECT 1 FROM contacts) THEN
        INSERT INTO contacts (id, version, created_at, updated_at, email, phone) VALUES
            ('6a64e78f-572c-5070-b100-9e1e0e156430', 1, now(), now(), 'nikoo.asadnejad.work@gmail.com', '+989101330730');
        INSERT INTO contact_links (owner_id, target_id, position)
        SELECT v.owner_id, v.target_id, v.position
        FROM (VALUES
            ('6a64e78f-572c-5070-b100-9e1e0e156430'::uuid, '09cb95da-e423-5531-80d6-b116fcfc1e3d'::uuid, 0),
            ('6a64e78f-572c-5070-b100-9e1e0e156430'::uuid, '934565cc-e54d-52d9-907d-b24c9b4a468a'::uuid, 1),
            ('6a64e78f-572c-5070-b100-9e1e0e156430'::uuid, '8b6cebb7-c34f-5661-9474-d63693dd3d11'::uuid, 2),
            ('6a64e78f-572c-5070-b100-9e1e0e156430'::uuid, 'e966bdb9-509c-5d90-9489-cdad229c1db0'::uuid, 3)
        ) AS v(owner_id, target_id, position)
        JOIN links t ON t.id = v.target_id;
        changed := true;
    END IF;

    IF NOT EXISTS (SELECT 1 FROM projects) THEN
        INSERT INTO projects (id, version, created_at, updated_at, slug, title, repository_url, description, type, status, display_order, featured_order) VALUES
            ('671e2a37-792b-54da-a588-89f32916d2b3', 1, now(), now(), 'security-knowledge-assistant', 'AI Security Knowledge Assistant', 'https://github.com/Nikoo-Asadnejad/Security-Knowledge-Assistant', 'Retrieval-Augmented Generation (RAG) over OWASP LLM security documentation using Python, FastAPI, LangChain, Qdrant, PostgreSQL and Ollama/Qwen. Parent–child chunking, bi-encoder dense embeddings, sparse BM25, reciprocal rank fusion (RRF) and cross-encoder reranking produce cited answers. Evaluated with Recall@3, Precision@3, MRR@3, nDCG@3, correctness and abstention.', 'Featured', 'Published', 0, 0),
            ('e7f28b06-a916-5c19-8d14-a65db93e3cf8', 1, now(), now(), 'devagent', 'DevAgent', 'https://github.com/Nikoo-Asadnejad/DevAgent', 'Turns GitHub issues into draft PRs using Python, FastAPI, LangGraph, Pydantic, OpenHands, Docker and Gitleaks. Runs Codex through the Agent Client Protocol (ACP) in isolated sandboxes; builds, tests and scans changes before opening a PR.', 'Featured', 'Published', 1, 1),
            ('45721385-4e4b-53c0-944f-40680c689045', 1, now(), now(), 'notification-service', 'NotificationService', 'https://github.com/Nikoo-Asadnejad/NotificationService', 'Microservice-based notification platform with asynchronous RabbitMQ messaging. Central API dispatches requests to dedicated email, SMS and push services for reliable, decoupled delivery.', 'Featured', 'Published', 2, 2),
            ('816410d2-e27e-5c25-a603-6e0104a6d684', 1, now(), now(), 'manufacturing-system', 'ManufacturingSystem', 'https://github.com/Nikoo-Asadnejad/ManufacturingSystem', '.NET 10 worker coordinating sensor-driven workflows and shared resources using immutable snapshots, TPL Dataflow (BroadcastBlock<T> and bounded BufferBlock<T>), bounded .NET Channels, SemaphoreSlim, Interlocked, Volatile and consistent resource ordering to avoid race conditions and deadlocks.', 'Featured', 'Published', 3, 3),
            ('9d00800c-a15d-59ac-8e10-2984aaf6e7d0', 1, now(), now(), 'observability', 'Observability', 'https://github.com/Nikoo-Asadnejad/Observability', 'A lightweight, extensible C# library that adds health checks, metrics, tracing, and logging to .NET applications with minimal setup.', 'Featured', 'Published', 4, 4),
            ('0b40108f-e46b-5ceb-af48-622a7c425465', 1, now(), now(), 'linkedin-post-creator-agent', 'LinkedIn Post Creator Agent', 'https://github.com/Nikoo-Asadnejad/post_creator_agent', 'Multi-agent Python system using LangChain (LCEL) and Ollama. Runs research when needed and parallel content/image agents to generate grounded, ready-to-publish LinkedIn posts.', 'Featured', 'Published', 5, 5),
            ('b736490f-d31e-5b00-a70c-a1d792c30974', 1, now(), now(), 'practical-bash-scripts', 'Practical Bash Scripts', 'https://github.com/Nikoo-Asadnejad/Practical_BashScripts', 'A collection of practical Linux scripts for system maintenance, monitoring, automation, service checks, backups, and operational alerts.', 'Featured', 'Published', 6, 6),
            ('a008eeac-9ace-5296-81f5-8632d7e55316', 1, now(), now(), 'kibana-dashboard-generator', 'Kibana Dashboard Generator', 'https://github.com/Nikoo-Asadnejad/kibana_dashboard_generator', 'Automatically generates Kibana dashboards from Swagger/OpenAPI, creating controller- and endpoint-level metric panels, including HTTP status distributions, for monitoring and anomaly detection.', 'Featured', 'Published', 7, 7),
            ('5648c9c4-ddd1-5f49-802e-f96062ac16db', 1, now(), now(), 'shopping-mcp', 'Shopping MCP', 'https://github.com/Nikoo-Asadnejad/Shopping-MCP', 'Read-only Model Context Protocol (MCP) tools for Iranian online stores, initially Digikala, with more stores planned. Searches and compares offers by needs and budget, summarizes reviews and exposes missing or uncertain information.', 'Featured', 'Published', 8, 8),
            ('dbcad709-78cc-5cde-af23-af7a98f139ee', 1, now(), now(), 'code-reviewer', 'CodeReviewer', 'https://github.com/Nikoo-Asadnejad/CodeReviewer', 'An AI-powered pull-request review system designed to automate code reviews across repositories, issue trackers, and multiple large language models.', 'Normal', 'Published', 9, NULL),
            ('72aa1004-0efd-5249-ba40-833e13b83365', 1, now(), now(), 'graceful-shutdown', 'GracefulShutdown', 'https://github.com/Nikoo-Asadnejad/GracefulShutdown', 'A lightweight .NET library for safely shutting down applications while allowing critical operations to complete, with support for draining and Kubernetes-aware application lifecycles.', 'Normal', 'Published', 10, NULL),
            ('e2855278-3216-52aa-b00c-749fc3014105', 1, now(), now(), 'product-service', 'ProductService', 'https://github.com/Nikoo-Asadnejad/ProductService', 'A sample product service that demonstrates Domain-Driven Design, CQRS, domain events, FluentValidation, and Clean Architecture for scalable and maintainable .NET applications.', 'Normal', 'Published', 11, NULL),
            ('554ebfbd-65ed-5c55-a8b9-92b65232ee68', 1, now(), now(), 'linux-commands-cheat-sheet', 'Linux Commands Cheat Sheet', 'https://github.com/Nikoo-Asadnejad/Linux-Commands-Cheat-Sheet', 'A practical reference for common Linux commands covering system navigation, files and permissions, process and service management, networking, SSH, package management, scheduling, and system monitoring.', 'Normal', 'Published', 12, NULL),
            ('1a85d12b-247f-5dbd-9543-85eee2891b2b', 1, now(), now(), 'design-patterns', 'DesignPatterns', 'https://github.com/Nikoo-Asadnejad/DesignPatterns', 'A practical C# guide to commonly used creational, structural, and behavioral design patterns, with explanations and examples that demonstrate their real-world application.', 'Normal', 'Published', 13, NULL),
            ('4a6a1b5e-85d6-551d-ae35-d2a886084778', 1, now(), now(), 'in-memory-event-broadcaster', 'InMemoryEventBroadcaster', 'https://github.com/Nikoo-Asadnejad/InMemoryEventBroadcaster', 'A bounded, in-process .NET 10 event distribution library that uses channels and TPL Dataflow to provide non-blocking publishing and isolated subscriber buffers.', 'Normal', 'Published', 14, NULL),
            ('ee070191-f909-5be8-a82c-e4967cb451f0', 1, now(), now(), 'python-scripts', 'Python Scripts', 'https://github.com/Nikoo-Asadnejad/python_scripts', 'A collection of focused, self-contained Python scripts for improving daily productivity and automating routine tasks.', 'Normal', 'Published', 15, NULL),
            ('24f58deb-05c7-5459-a2f0-e86c86f2365c', 1, now(), now(), 'linux-nfs-file-sharing', 'Linux NFS File Sharing', 'https://github.com/Nikoo-Asadnejad/Linux-NFS-FileSharing', 'A practical guide to configuring NFS server and client file sharing on Linux, including exports, permissions, firewall rules, service management, mounting, and verification.', 'Normal', 'Published', 16, NULL);
        INSERT INTO project_skills (owner_id, skill_id, position, featured_position)
        SELECT v.owner_id, v.skill_id, v.position, v.featured_position
        FROM (VALUES
            ('671e2a37-792b-54da-a588-89f32916d2b3'::uuid, 'cceb32ed-f73f-5771-9701-18160bf14744'::uuid, 0, 0),
            ('671e2a37-792b-54da-a588-89f32916d2b3'::uuid, '6d0e5e32-f629-53f7-8147-1f583c3abae2'::uuid, 1, NULL::integer),
            ('671e2a37-792b-54da-a588-89f32916d2b3'::uuid, 'a7c8381b-6050-571e-b1f7-f4ce2644075e'::uuid, 2, NULL::integer),
            ('671e2a37-792b-54da-a588-89f32916d2b3'::uuid, 'bfdbd12a-7407-5eb7-b79d-ef633effb480'::uuid, 3, NULL::integer),
            ('671e2a37-792b-54da-a588-89f32916d2b3'::uuid, '805fafa4-283d-5050-82f1-bd1864c69e22'::uuid, 4, NULL::integer),
            ('671e2a37-792b-54da-a588-89f32916d2b3'::uuid, '1c21cb91-381a-5d73-b90e-e9f9ab5d4789'::uuid, 5, NULL::integer),
            ('671e2a37-792b-54da-a588-89f32916d2b3'::uuid, 'a1cffa54-1b37-5555-ac27-17398b3c2923'::uuid, 6, NULL::integer),
            ('671e2a37-792b-54da-a588-89f32916d2b3'::uuid, 'eb6f1458-bd0f-5074-aebb-a8667a8166dd'::uuid, 7, NULL::integer),
            ('671e2a37-792b-54da-a588-89f32916d2b3'::uuid, 'f2959604-8139-5cbf-a9b3-2bd3e4365301'::uuid, 8, 3),
            ('671e2a37-792b-54da-a588-89f32916d2b3'::uuid, '738ee065-a372-5546-acd5-6313c8950ea9'::uuid, 9, NULL::integer),
            ('671e2a37-792b-54da-a588-89f32916d2b3'::uuid, 'dc833ad2-42f6-5cd7-aef7-1baee553e0e9'::uuid, 10, NULL::integer),
            ('671e2a37-792b-54da-a588-89f32916d2b3'::uuid, '5baf56d0-6f61-529b-b569-407d7452fdfd'::uuid, 11, NULL::integer),
            ('671e2a37-792b-54da-a588-89f32916d2b3'::uuid, '1a921dbe-feea-566f-88cc-4e9c8ad6e67f'::uuid, 12, 4),
            ('671e2a37-792b-54da-a588-89f32916d2b3'::uuid, '121297f4-5f3e-5577-a20f-4a9c83abfec1'::uuid, 13, 2),
            ('671e2a37-792b-54da-a588-89f32916d2b3'::uuid, '166d6704-2041-567a-8392-6598bb4b189b'::uuid, 14, 1),
            ('671e2a37-792b-54da-a588-89f32916d2b3'::uuid, '138bf835-7efa-564f-8746-70d6de494a20'::uuid, 15, NULL::integer),
            ('671e2a37-792b-54da-a588-89f32916d2b3'::uuid, '6605f52f-b88f-54c4-8bfc-a4efae046fa5'::uuid, 16, NULL::integer),
            ('e7f28b06-a916-5c19-8d14-a65db93e3cf8'::uuid, 'cceb32ed-f73f-5771-9701-18160bf14744'::uuid, 0, NULL::integer),
            ('e7f28b06-a916-5c19-8d14-a65db93e3cf8'::uuid, '6d0e5e32-f629-53f7-8147-1f583c3abae2'::uuid, 1, NULL::integer),
            ('e7f28b06-a916-5c19-8d14-a65db93e3cf8'::uuid, '2501323a-9cfb-52fa-b922-b0327749c364'::uuid, 2, NULL::integer),
            ('e7f28b06-a916-5c19-8d14-a65db93e3cf8'::uuid, 'eeb85581-b63f-58e8-8a91-16210906916d'::uuid, 3, NULL::integer),
            ('e7f28b06-a916-5c19-8d14-a65db93e3cf8'::uuid, 'bf85c163-3ccd-5174-84a4-de6850da9b16'::uuid, 4, NULL::integer),
            ('e7f28b06-a916-5c19-8d14-a65db93e3cf8'::uuid, 'cda0683e-a258-5812-8dc4-35a73feebbae'::uuid, 5, NULL::integer),
            ('e7f28b06-a916-5c19-8d14-a65db93e3cf8'::uuid, 'b8ed3dd7-67cf-5f48-90d8-3583dc81322b'::uuid, 6, NULL::integer),
            ('e7f28b06-a916-5c19-8d14-a65db93e3cf8'::uuid, 'feb5b2fa-e11e-5cf8-8f4e-e1eb31bc950a'::uuid, 7, NULL::integer),
            ('e7f28b06-a916-5c19-8d14-a65db93e3cf8'::uuid, '985322e4-05b2-5d7e-8842-22f2dd275544'::uuid, 8, NULL::integer),
            ('45721385-4e4b-53c0-944f-40680c689045'::uuid, 'ad111e4c-295a-5035-b687-ee89c57fa3c2'::uuid, 0, NULL::integer),
            ('45721385-4e4b-53c0-944f-40680c689045'::uuid, '57363a09-0ccf-553d-bd0d-c2a24b0c0c37'::uuid, 1, NULL::integer),
            ('45721385-4e4b-53c0-944f-40680c689045'::uuid, 'b6636336-0b6b-5ca5-b779-07e3bac39023'::uuid, 2, NULL::integer),
            ('45721385-4e4b-53c0-944f-40680c689045'::uuid, 'ce7954bc-912b-5f62-856e-4c16e40db722'::uuid, 3, NULL::integer),
            ('816410d2-e27e-5c25-a603-6e0104a6d684'::uuid, 'ad111e4c-295a-5035-b687-ee89c57fa3c2'::uuid, 0, NULL::integer),
            ('816410d2-e27e-5c25-a603-6e0104a6d684'::uuid, 'e5b8d0ec-6659-5052-bf80-d93e0cda7adf'::uuid, 1, NULL::integer),
            ('816410d2-e27e-5c25-a603-6e0104a6d684'::uuid, 'f00c30e1-5fae-52a0-ad72-373138137d20'::uuid, 2, NULL::integer),
            ('816410d2-e27e-5c25-a603-6e0104a6d684'::uuid, '7dcceef1-328a-586a-88cc-7f2e381ce950'::uuid, 3, NULL::integer),
            ('816410d2-e27e-5c25-a603-6e0104a6d684'::uuid, '943bf086-60e8-5fc7-b055-1a93a8e71110'::uuid, 4, NULL::integer),
            ('816410d2-e27e-5c25-a603-6e0104a6d684'::uuid, '74d5c35c-6a9f-5d29-8cd6-41dab8b8505d'::uuid, 5, NULL::integer),
            ('9d00800c-a15d-59ac-8e10-2984aaf6e7d0'::uuid, 'ad111e4c-295a-5035-b687-ee89c57fa3c2'::uuid, 0, NULL::integer),
            ('9d00800c-a15d-59ac-8e10-2984aaf6e7d0'::uuid, '57363a09-0ccf-553d-bd0d-c2a24b0c0c37'::uuid, 1, NULL::integer),
            ('9d00800c-a15d-59ac-8e10-2984aaf6e7d0'::uuid, '1860ec57-f62c-5a20-a943-69208d6bf85b'::uuid, 2, NULL::integer),
            ('9d00800c-a15d-59ac-8e10-2984aaf6e7d0'::uuid, '916a4749-f7a5-5131-8c4d-700497068886'::uuid, 3, NULL::integer),
            ('0b40108f-e46b-5ceb-af48-622a7c425465'::uuid, 'cceb32ed-f73f-5771-9701-18160bf14744'::uuid, 0, NULL::integer),
            ('0b40108f-e46b-5ceb-af48-622a7c425465'::uuid, 'a7c8381b-6050-571e-b1f7-f4ce2644075e'::uuid, 1, NULL::integer),
            ('0b40108f-e46b-5ceb-af48-622a7c425465'::uuid, 'a21ce792-a2ae-5042-82a4-79f5b4800661'::uuid, 2, NULL::integer),
            ('0b40108f-e46b-5ceb-af48-622a7c425465'::uuid, 'bfdbd12a-7407-5eb7-b79d-ef633effb480'::uuid, 3, NULL::integer),
            ('0b40108f-e46b-5ceb-af48-622a7c425465'::uuid, 'f79dfc9f-cc8a-5bb0-86d9-2065779bf124'::uuid, 4, NULL::integer),
            ('b736490f-d31e-5b00-a70c-a1d792c30974'::uuid, 'ab825e53-05be-593f-a611-057d497ee7f0'::uuid, 0, NULL::integer),
            ('b736490f-d31e-5b00-a70c-a1d792c30974'::uuid, '15f6d64d-d4b7-591a-b825-d5b961e83139'::uuid, 1, NULL::integer),
            ('b736490f-d31e-5b00-a70c-a1d792c30974'::uuid, '4abd773f-0c52-5302-8deb-7c4f0c2282f8'::uuid, 2, NULL::integer),
            ('a008eeac-9ace-5296-81f5-8632d7e55316'::uuid, 'cceb32ed-f73f-5771-9701-18160bf14744'::uuid, 0, NULL::integer),
            ('a008eeac-9ace-5296-81f5-8632d7e55316'::uuid, 'a80367de-5e35-5380-ad64-67b648f43781'::uuid, 1, NULL::integer),
            ('a008eeac-9ace-5296-81f5-8632d7e55316'::uuid, '7ee1325d-5863-582c-8203-4ff1345bc619'::uuid, 2, NULL::integer),
            ('a008eeac-9ace-5296-81f5-8632d7e55316'::uuid, '916a4749-f7a5-5131-8c4d-700497068886'::uuid, 3, NULL::integer),
            ('5648c9c4-ddd1-5f49-802e-f96062ac16db'::uuid, 'cceb32ed-f73f-5771-9701-18160bf14744'::uuid, 0, NULL::integer),
            ('5648c9c4-ddd1-5f49-802e-f96062ac16db'::uuid, '9ea80053-33d7-5507-9784-1aa5d42d8fe2'::uuid, 1, NULL::integer),
            ('5648c9c4-ddd1-5f49-802e-f96062ac16db'::uuid, '3c95a1d4-a87d-5188-a0b8-91898b89e2e4'::uuid, 2, NULL::integer),
            ('5648c9c4-ddd1-5f49-802e-f96062ac16db'::uuid, '6d0e5e32-f629-53f7-8147-1f583c3abae2'::uuid, 3, NULL::integer),
            ('5648c9c4-ddd1-5f49-802e-f96062ac16db'::uuid, 'feb5b2fa-e11e-5cf8-8f4e-e1eb31bc950a'::uuid, 4, NULL::integer),
            ('5648c9c4-ddd1-5f49-802e-f96062ac16db'::uuid, '42fd505e-c374-5674-8a15-8f2fce40eccc'::uuid, 5, NULL::integer),
            ('dbcad709-78cc-5cde-af23-af7a98f139ee'::uuid, 'ad111e4c-295a-5035-b687-ee89c57fa3c2'::uuid, 0, NULL::integer),
            ('dbcad709-78cc-5cde-af23-af7a98f139ee'::uuid, '57363a09-0ccf-553d-bd0d-c2a24b0c0c37'::uuid, 1, NULL::integer),
            ('dbcad709-78cc-5cde-af23-af7a98f139ee'::uuid, 'b118cdfd-40df-59e4-97fe-97b9986f1374'::uuid, 2, NULL::integer),
            ('dbcad709-78cc-5cde-af23-af7a98f139ee'::uuid, '90fb4fba-286f-50c2-bc92-15089d1219af'::uuid, 3, NULL::integer),
            ('72aa1004-0efd-5249-ba40-833e13b83365'::uuid, 'ad111e4c-295a-5035-b687-ee89c57fa3c2'::uuid, 0, NULL::integer),
            ('72aa1004-0efd-5249-ba40-833e13b83365'::uuid, '57363a09-0ccf-553d-bd0d-c2a24b0c0c37'::uuid, 1, NULL::integer),
            ('72aa1004-0efd-5249-ba40-833e13b83365'::uuid, '0aa74fe8-d22d-5585-a35e-898ebdc65b21'::uuid, 2, NULL::integer),
            ('72aa1004-0efd-5249-ba40-833e13b83365'::uuid, 'f6ef5d90-a96f-5307-afca-3840b80b5029'::uuid, 3, NULL::integer),
            ('e2855278-3216-52aa-b00c-749fc3014105'::uuid, 'ad111e4c-295a-5035-b687-ee89c57fa3c2'::uuid, 0, NULL::integer),
            ('e2855278-3216-52aa-b00c-749fc3014105'::uuid, '57363a09-0ccf-553d-bd0d-c2a24b0c0c37'::uuid, 1, NULL::integer),
            ('e2855278-3216-52aa-b00c-749fc3014105'::uuid, '5ff41fe9-6b14-5d1b-8905-4d2fa165c3b4'::uuid, 2, NULL::integer),
            ('e2855278-3216-52aa-b00c-749fc3014105'::uuid, '2f6a8d23-6018-5582-adf1-be254809ddc4'::uuid, 3, NULL::integer),
            ('554ebfbd-65ed-5c55-a8b9-92b65232ee68'::uuid, '15f6d64d-d4b7-591a-b825-d5b961e83139'::uuid, 0, NULL::integer),
            ('554ebfbd-65ed-5c55-a8b9-92b65232ee68'::uuid, 'af9ce8c0-2aa9-55f4-8598-1f8c291dd425'::uuid, 1, NULL::integer),
            ('554ebfbd-65ed-5c55-a8b9-92b65232ee68'::uuid, '1ccefd53-2783-592e-a9cc-e86edb88c08d'::uuid, 2, NULL::integer),
            ('554ebfbd-65ed-5c55-a8b9-92b65232ee68'::uuid, '0edde488-c75e-50d0-8380-014a76c7ee91'::uuid, 3, NULL::integer),
            ('1a85d12b-247f-5dbd-9543-85eee2891b2b'::uuid, 'ad111e4c-295a-5035-b687-ee89c57fa3c2'::uuid, 0, NULL::integer),
            ('1a85d12b-247f-5dbd-9543-85eee2891b2b'::uuid, '57363a09-0ccf-553d-bd0d-c2a24b0c0c37'::uuid, 1, NULL::integer),
            ('1a85d12b-247f-5dbd-9543-85eee2891b2b'::uuid, '4f8d93de-6b49-5886-be8d-b0181582ee9d'::uuid, 2, NULL::integer),
            ('1a85d12b-247f-5dbd-9543-85eee2891b2b'::uuid, '65a817a5-b9b4-539d-9c57-ce33728d594b'::uuid, 3, NULL::integer),
            ('4a6a1b5e-85d6-551d-ae35-d2a886084778'::uuid, 'ad111e4c-295a-5035-b687-ee89c57fa3c2'::uuid, 0, NULL::integer),
            ('4a6a1b5e-85d6-551d-ae35-d2a886084778'::uuid, 'e5b8d0ec-6659-5052-bf80-d93e0cda7adf'::uuid, 1, NULL::integer),
            ('4a6a1b5e-85d6-551d-ae35-d2a886084778'::uuid, '943bf086-60e8-5fc7-b055-1a93a8e71110'::uuid, 2, NULL::integer),
            ('4a6a1b5e-85d6-551d-ae35-d2a886084778'::uuid, '7dcceef1-328a-586a-88cc-7f2e381ce950'::uuid, 3, NULL::integer),
            ('ee070191-f909-5be8-a82c-e4967cb451f0'::uuid, 'cceb32ed-f73f-5771-9701-18160bf14744'::uuid, 0, NULL::integer),
            ('ee070191-f909-5be8-a82c-e4967cb451f0'::uuid, 'aa30d7c0-ca25-580e-8d98-bd6d7725aeab'::uuid, 1, NULL::integer),
            ('ee070191-f909-5be8-a82c-e4967cb451f0'::uuid, '4abd773f-0c52-5302-8deb-7c4f0c2282f8'::uuid, 2, NULL::integer),
            ('24f58deb-05c7-5459-a2f0-e86c86f2365c'::uuid, '15f6d64d-d4b7-591a-b825-d5b961e83139'::uuid, 0, NULL::integer),
            ('24f58deb-05c7-5459-a2f0-e86c86f2365c'::uuid, 'd401306a-97d7-5251-829f-471140cf316a'::uuid, 1, NULL::integer),
            ('24f58deb-05c7-5459-a2f0-e86c86f2365c'::uuid, 'af9ce8c0-2aa9-55f4-8598-1f8c291dd425'::uuid, 2, NULL::integer),
            ('24f58deb-05c7-5459-a2f0-e86c86f2365c'::uuid, '1ccefd53-2783-592e-a9cc-e86edb88c08d'::uuid, 3, NULL::integer)
        ) AS v(owner_id, skill_id, position, featured_position)
        JOIN skills t ON t.id = v.skill_id;
        changed := true;
    END IF;

    IF NOT EXISTS (SELECT 1 FROM articles) THEN
        INSERT INTO articles (id, version, created_at, updated_at, slug, title, description, medium_url, body, image, metadata, type, status, published_on, display_order, featured_order) VALUES
            ('1c5edbcd-a15a-593f-a39d-3ad7dfeec57e', 1, now(), now(), 'how-to-evaluate-a-rag-pipeline-the-metrics-that-matter', 'How to Evaluate a RAG Pipeline: The Metrics That Matter', 'A practical guide to measuring retrieval, ranking, and answer quality in RAG pipelines, with evaluation results from my Security Knowledge Assistant and checks for citations, abstention, latency, and cost.', 'https://medium.com/@nikoo.asadnejad.work/how-to-evaluate-a-rag-pipeline-the-metrics-that-matter-ef02059317cc', '', '{}'::jsonb, '{"Tags":[]}'::jsonb, 'Normal', 'Published', '2026-12-17', 0, NULL),
            ('28d27141-5d86-5eaa-84b8-eda1430152c9', 1, now(), now(), 'your-rag-found-the-right-topic-did-it-find-the-right-answer', 'Your RAG Found the Right Topic. Did It Find the Right Answer?', 'How bi-encoders, cross-encoders, and reranking help RAG pipelines select passages that answer the question, with practical guidance on evaluation and tradeoffs.', 'https://medium.com/@nikoo.asadnejad.work/your-rag-found-the-right-topic-did-it-find-the-right-answer-f97cb97622ca', '', '{}'::jsonb, '{"Tags":[]}'::jsonb, 'Featured', 'Published', '2026-11-19', 1, 0),
            ('0ca5b41c-2f3b-53c8-8b71-1d7ec0a510cb', 1, now(), now(), 'understanding-langchain-from-workflows-to-intelligent-agents', 'Understanding LangChain: From Workflows to Intelligent Agents', 'A practical introduction to AI agents, ReAct, tool calling, and guardrails—and how they let LangChain applications make decisions beyond predefined workflows.', 'https://medium.com/@nikoo.asadnejad.work/understanding-langchain-from-workflows-to-intelligent-agents-8593a2bdbe81', '', '{}'::jsonb, '{"Tags":[]}'::jsonb, 'Normal', 'Published', '2026-07-25', 2, NULL),
            ('a65c924b-b366-57a5-856c-524f38f63028', 1, now(), now(), 'understanding-langchain-building-intelligent-workflows', 'Understanding LangChain: Building Intelligent Workflows', 'How sequential, parallel, conditional, branching, and dynamic chains connect LangChain building blocks into structured AI workflows.', 'https://medium.com/@nikoo.asadnejad.work/understanding-langchain-building-intelligent-workflows-765354005151', '', '{}'::jsonb, '{"Tags":[]}'::jsonb, 'Normal', 'Published', '2026-07-24', 3, NULL),
            ('59845cf5-ca2f-5488-ab13-490614953e0e', 1, now(), now(), 'understanding-langchain-the-building-blocks-of-modern-ai-applications', 'Understanding LangChain: The Building Blocks of Modern AI Applications', 'An accessible guide to the chat models, messages, runnables, output parsers, callbacks, and middleware behind modern LangChain applications.', 'https://medium.com/@nikoo.asadnejad.work/understanding-langchain-the-building-blocks-of-modern-ai-applications-df56924076e4', '', '{}'::jsonb, '{"Tags":[]}'::jsonb, 'Normal', 'Published', '2026-07-24', 4, NULL),
            ('c3ba866b-a380-574f-92f5-fca366988847', 1, now(), now(), 'understanding-event-sourcing-events-aggregates-streams-and-projections', 'Understanding Event Sourcing: Events, Aggregates, Streams, and Projections', 'Part two of the Event Sourcing series explains immutable events, aggregate rules, event streams, rehydration, snapshots, and query-ready projections.', 'https://medium.com/@nikoo.asadnejad.work/understanding-event-sourcing-events-aggregates-streams-and-projections-5c69665d9bbd', '', '{}'::jsonb, '{"Tags":[]}'::jsonb, 'Normal', 'Published', '2026-06-18', 5, NULL),
            ('8535cbef-1f80-5caf-9ac2-8423df0c4e69', 1, now(), now(), 'why-crud-isn-t-enough-an-introduction-to-event-sourcing', 'Why CRUD Isn’t Enough: An Introduction to Event Sourcing', 'An introduction to the limits of current-state CRUD storage and how immutable event histories improve auditability, temporal analysis, and business workflows.', 'https://medium.com/@nikoo.asadnejad.work/why-crud-isnt-enough-an-introduction-to-event-sourcing-e62b32786ab6', '', '{}'::jsonb, '{"Tags":[]}'::jsonb, 'Normal', 'Published', '2026-06-18', 6, NULL),
            ('b0d80d56-1243-50ae-8c43-398cf41b5f79', 1, now(), now(), 'stop-guessing-why-your-api-is-slow-a-practical-guide-to-observability-with-opentelemetry', 'Stop Guessing Why Your API Is Slow: A Practical Guide to Observability with OpenTelemetry', 'A practical guide to using logs, metrics, traces, and OpenTelemetry to investigate slow APIs with evidence instead of guesswork.', 'https://medium.com/@nikoo.asadnejad.work/stop-guessing-why-your-api-is-slow-a-practical-guide-to-observability-with-opentelemetry-d3a43ce6795b', '', '{}'::jsonb, '{"Tags":[]}'::jsonb, 'Normal', 'Published', '2026-06-11', 7, NULL),
            ('dbe7d802-0f75-525c-8883-ba4bf6ef76f1', 1, now(), now(), 'c-multithreading-and-asynchronous-programming-interview-questions-every-net-developer-should-know', 'C# Multithreading and Asynchronous Programming: Interview Questions Every .NET Developer Should Know', 'A focused review of advanced C# multithreading and asynchronous programming concepts through the questions .NET engineers commonly face in interviews.', 'https://medium.com/@nikoo.asadnejad.work/c-multithreading-and-asynchronous-programming-interview-questions-every-net-developer-should-know-d371311320d8', '', '{}'::jsonb, '{"Tags":[]}'::jsonb, 'Normal', 'Published', '2026-06-05', 8, NULL),
            ('c5312885-bc19-5a6f-bb1c-468e7e80b59b', 1, now(), now(), 'inside-modern-ai-search-rag-embeddings-vector-databases-and-similarity-algorithms', 'Inside Modern AI Search: RAG, Embeddings, Vector Databases, and Similarity Algorithms', 'A tour of modern retrieval systems covering embeddings, dense and sparse vectors, hybrid search, similarity metrics, vector databases, and the RAG pipeline.', 'https://medium.com/@nikoo.asadnejad.work/inside-modern-ai-search-rag-embeddings-vector-databases-and-similarity-algorithms-b282342e0286', '', '{}'::jsonb, '{"Tags":[]}'::jsonb, 'Normal', 'Published', '2026-06-04', 9, NULL),
            ('9d308145-1e4f-5bbc-b2cd-4a7696a648bc', 1, now(), now(), 'owasp-top-10-2026-the-most-critical-web-application-security-risks-every-developer-should-understand', 'OWASP Top 10 (2026): The Most Critical Web Application Security Risks Every Developer Should Understand', 'A developer-focused explanation of the OWASP Top 10 security risks, why each category matters, and practical ways to reduce exposure in modern applications.', 'https://medium.com/@nikoo.asadnejad.work/owasp-top-10-2026-the-most-critical-web-application-security-risks-every-developer-should-d41531188c9a', '', '{}'::jsonb, '{"Tags":[]}'::jsonb, 'Featured', 'Published', '2026-06-02', 10, 1),
            ('9c25dea9-997e-564b-bf09-46457d54c8af', 1, now(), now(), 'ai-vs-machine-learning-vs-neural-networks-vs-deep-learning', 'AI vs. Machine Learning vs. Neural Networks vs. Deep Learning', 'Clear explanations of how AI, machine learning, neural networks, and deep learning relate to one another, including the algorithms and architectures behind them.', 'https://medium.com/@nikoo.asadnejad.work/ai-vs-machine-learning-vs-neural-networks-vs-deep-learning-bc709468f863', '', '{}'::jsonb, '{"Tags":[]}'::jsonb, 'Featured', 'Published', '2025-11-24', 11, 2),
            ('ae52ab74-53e9-5d01-ba98-8d12ead8133b', 1, now(), now(), 'understanding-the-model-context-protocol-mcp-how-ai-apps-connect-to-the-world', 'Understanding the Model Context Protocol (MCP): How AI Apps Connect to the World', 'How MCP hosts, clients, servers, data layers, and transports give AI applications a standardized way to use external tools, data, and actions.', 'https://medium.com/@nikoo.asadnejad.work/understanding-the-model-context-protocol-mcp-how-ai-apps-connect-to-the-world-1d62690c2ec9', '', '{}'::jsonb, '{"Tags":[]}'::jsonb, 'Featured', 'Published', '2025-11-13', 12, 3),
            ('ab2b6e2a-183a-56ee-981c-b5d1e5e98d3a', 1, now(), now(), 'from-monoliths-to-societies-understanding-agent-oriented-software-engineering-aose', 'From Monoliths to Societies: Understanding Agent-Oriented Software Engineering (AOSE)', 'An introduction to software systems built as societies of autonomous, goal-oriented agents that communicate, coordinate, and adapt to changing environments.', 'https://medium.com/@nikoo.asadnejad.work/from-monoliths-to-societies-understanding-agent-oriented-software-engineering-aose-6552d52c3514', '', '{}'::jsonb, '{"Tags":[]}'::jsonb, 'Normal', 'Published', '2025-09-10', 13, NULL),
            ('414c49a0-a276-5296-99f5-83499368a059', 1, now(), now(), 'the-ultimate-guide-to-deployment-strategies-blue-green-canary-rolling-and-beyond', 'The Ultimate Guide to Deployment Strategies: Blue-Green, Canary, Rolling, and Beyond', 'A comparison of recreate, rolling, blue-green, canary, shadow, A/B, feature-flag, and progressive deployment strategies and their tradeoffs.', 'https://medium.com/@nikoo.asadnejad.work/the-ultimate-guide-to-deployment-strategies-blue-green-canary-rolling-and-beyond-a5b916aed693', '', '{}'::jsonb, '{"Tags":[]}'::jsonb, 'Normal', 'Published', '2025-09-01', 14, NULL),
            ('397855a4-77b7-5657-b6eb-470f0317ee70', 1, now(), now(), 'cracking-the-code-why-you-should-finally-learn-design-patterns', 'Cracking the Code: Why You Should Finally Learn Design Patterns', 'Why recurring design problems deserve reusable solutions, and how design patterns help developers replace boilerplate with clearer, more maintainable structures.', 'https://medium.com/@nikoo.asadnejad.work/cracking-the-code-why-you-should-finally-learn-design-patterns-e604b830bae9', '', '{}'::jsonb, '{"Tags":[]}'::jsonb, 'Normal', 'Published', '2025-07-05', 15, NULL),
            ('e4812586-b4f5-5177-8017-acd23cc9b635', 1, now(), now(), 'managing-the-secure-software-development-life-cycle-bridging-methodologies-and-management', 'Managing the Secure Software Development Life Cycle: Bridging Methodologies and Management', 'A management-oriented look at integrating security across planning, design, implementation, testing, deployment, and maintenance in the software lifecycle.', 'https://medium.com/@nikoo.asadnejad.work/managing-the-secure-software-development-life-cycle-bridging-methodologies-and-management-3360ce472588', '', '{}'::jsonb, '{"Tags":[]}'::jsonb, 'Normal', 'Published', '2025-06-04', 16, NULL),
            ('49e7ebdb-eb74-5fa1-bad8-4ca2835bc375', 1, now(), now(), 'domain-driven-design-ddd-a-practical-guide-for-developers-who-want-to-build-real-business-software', 'Domain-Driven Design (DDD): A Practical Guide for Developers Who Want to Build Real Business Software', 'A jargon-light guide to domains, subdomains, ubiquitous language, bounded contexts, and modeling software around real business rules.', 'https://medium.com/@nikoo.asadnejad.work/domain-driven-design-ddd-a-practical-guide-for-developers-who-want-to-build-real-business-6baaf0d11941', '', '{}'::jsonb, '{"Tags":[]}'::jsonb, 'Normal', 'Published', '2025-05-09', 17, NULL),
            ('ed617b6b-4764-5337-8777-a0b27a560cfa', 1, now(), now(), 'how-generative-ai-and-large-language-models-are-transforming-software', 'How Generative AI and Large Language Models Are Transforming Software', 'An introduction to generative AI and LLM foundations—from tokens, transformers, and attention to sampling and context management—and their impact on software products.', 'https://medium.com/@nikoo.asadnejad.work/how-generative-ai-and-large-language-models-are-transforming-software-5e06c74b420b', '', '{}'::jsonb, '{"Tags":[]}'::jsonb, 'Normal', 'Published', '2025-05-02', 18, NULL),
            ('94a8c229-90a8-58dd-a028-5a3bfc8e4e2a', 1, now(), now(), 'understanding-acid-principles-in-dbms', 'Understanding ACID Principles in DBMS', 'A clear explanation of atomicity, consistency, isolation, and durability and how these guarantees protect data integrity and reliability in transactional systems.', 'https://medium.com/@nikoo.asadnejad.work/understanding-acid-principles-in-dbms-9435e81070b4', '', '{}'::jsonb, '{"Tags":[]}'::jsonb, 'Normal', 'Published', '2025-03-06', 19, NULL),
            ('b9121a5b-5508-5756-8613-0a398367f85b', 1, now(), now(), 'the-ultimate-guide-to-kubernetes-tools-management-monitoring-and-security', 'The Ultimate Guide to Kubernetes Tools: Management, Monitoring, and Security', 'A survey of tools that simplify Kubernetes cluster management, deployment, monitoring, networking, and security, with guidance on where each fits.', 'https://medium.com/@nikoo.asadnejad.work/the-ultimate-guide-to-kubernetes-tools-management-monitoring-and-security-83ab519c7a29', '', '{}'::jsonb, '{"Tags":[]}'::jsonb, 'Normal', 'Published', '2025-02-27', 20, NULL),
            ('bd8a496f-b5be-578a-ac57-48c5c5becaad', 1, now(), now(), 'essential-concepts-every-software-engineer-must-know', 'Essential Concepts Every Software Engineer Must Know', 'A broad guide to the fundamental data structures, algorithms, architecture practices, quality principles, and tools engineers use to build maintainable systems.', 'https://medium.com/@nikoo.asadnejad.work/essential-concepts-every-software-engineer-must-know-43a9cf6b7ef2', '', '{}'::jsonb, '{"Tags":[]}'::jsonb, 'Normal', 'Published', '2025-02-21', 21, NULL),
            ('94e5de3f-00eb-5a31-935d-b868199af155', 1, now(), now(), 'understanding-kubernetes-horizontal-pod-autoscaler-hpa', 'Understanding Kubernetes Horizontal Pod Autoscaler (HPA)', 'How Kubernetes HPA responds to changing demand, the metrics and configuration it relies on, and the role it plays in efficient application scaling.', 'https://medium.com/@nikoo.asadnejad.work/understanding-kubernetes-horizontal-pod-autoscaler-hpa-be134344706e', '', '{}'::jsonb, '{"Tags":[]}'::jsonb, 'Normal', 'Published', '2025-02-21', 22, NULL),
            ('1a6c723a-8fff-5369-b8ef-ec1abcee6a83', 1, now(), now(), 'unleashing-kubernetes-deploying-scalable-and-resilient-stateless-applications', 'Unleashing Kubernetes: Deploying Scalable and Resilient Stateless Applications', 'A practical introduction to deploying stateless workloads on Kubernetes for repeatable releases, horizontal scaling, and resilient operation.', 'https://medium.com/@nikoo.asadnejad.work/unleashing-kubernetes-deploying-scalable-and-resilient-stateless-applications-24075643cfae', '', '{}'::jsonb, '{"Tags":[]}'::jsonb, 'Normal', 'Published', '2025-02-01', 23, NULL),
            ('c71bc7ab-7cf1-58c9-b4ac-ced8d08ec35b', 1, now(), now(), 'kubernetes-architecture-an-in-depth-exploration', 'Kubernetes Architecture: An In-Depth Exploration', 'A detailed walkthrough of Kubernetes architecture and the control-plane and worker-node components that coordinate deployment, scaling, and cluster management.', 'https://medium.com/@nikoo.asadnejad.work/kubernetes-architecture-an-in-depth-exploration-4c625c65fa36', '', '{}'::jsonb, '{"Tags":[]}'::jsonb, 'Normal', 'Published', '2025-01-14', 24, NULL),
            ('deaef9a4-adc8-5204-a754-ac443ce5b79f', 1, now(), now(), 'common-pitfalls-in-net-development-and-how-to-avoid-them', 'Common Pitfalls in .NET Development and How to Avoid Them', 'A review of common .NET mistakes that undermine performance, reliability, and maintainability, with practical guidance for avoiding them.', 'https://medium.com/@nikoo.asadnejad.work/common-pitfalls-in-net-development-and-how-to-avoid-them-91854cb6a014', '', '{}'::jsonb, '{"Tags":[]}'::jsonb, 'Normal', 'Published', '2025-01-10', 25, NULL),
            ('cac337a5-c840-53f9-9d76-1e4306dd9dd7', 1, now(), now(), 'data-structures-in-c', 'Data Structures in C#', 'A practical comparison of core and concurrent C# data structures, their performance characteristics, and the workloads each collection best supports.', 'https://medium.com/@nikoo.asadnejad.work/data-structures-in-c-f88c310227af', '', '{}'::jsonb, '{"Tags":[]}'::jsonb, 'Normal', 'Published', '2025-01-03', 26, NULL),
            ('c88ee3d2-140f-5373-98e6-c386a3d2cb4a', 1, now(), now(), 'microservices-at-scale-docker-swarm-s-load-balancing-and-raft-consensus-mechanisms', 'Microservices at Scale: Docker Swarm’s Load Balancing and Raft Consensus Mechanisms', 'How Docker Swarm uses service discovery, load balancing, and Raft consensus to coordinate scalable, fault-tolerant microservice deployments.', 'https://medium.com/@nikoo.asadnejad.work/microservices-at-scale-docker-swarms-load-balancing-and-raft-consensus-mechanisms-6a90af924e98', '', '{}'::jsonb, '{"Tags":[]}'::jsonb, 'Normal', 'Published', '2025-01-03', 27, NULL),
            ('a9d460d5-ca4f-5e01-af5e-a252947efc0b', 1, now(), now(), 'cloud-computing-vs-serverless-computing', 'Cloud Computing vs. Serverless Computing', 'A comparison of traditional cloud and serverless models across infrastructure control, scaling, operational effort, cost, and suitable workloads.', 'https://medium.com/@nikoo.asadnejad.work/cloud-computing-vs-serverless-computing-1acf8324b5eb', '', '{}'::jsonb, '{"Tags":[]}'::jsonb, 'Normal', 'Published', '2024-12-27', 28, NULL),
            ('4ade368e-19b3-561e-a8ff-1fb756d63b18', 1, now(), now(), 'cloud-computing-and-its-ontology', 'Cloud Computing and Its Ontology', 'An overview of cloud computing concepts and the vocabulary that connects service models, deployment models, resources, providers, and consumers.', 'https://medium.com/@nikoo.asadnejad.work/cloud-computing-and-its-ontology-fe64dc1adea3', '', '{}'::jsonb, '{"Tags":[]}'::jsonb, 'Normal', 'Published', '2024-12-27', 29, NULL),
            ('1ccab96d-fd14-5d0e-806b-bc7a0de1c181', 1, now(), now(), 'c-multithreading-and-concurrency-a-comprehensive-overview', 'C# Multithreading and Concurrency: A Comprehensive Overview', 'A foundation in C# concurrency and multithreading, explaining how applications coordinate multiple operations while staying responsive and correct.', 'https://medium.com/@nikoo.asadnejad.work/c-multithreading-and-concurrency-a-comprehensive-overview-08b0734a7a0e', '', '{}'::jsonb, '{"Tags":[]}'::jsonb, 'Normal', 'Published', '2024-11-21', 30, NULL),
            ('3e643f4e-2a79-505a-aadc-a0dbdda9ffde', 1, now(), now(), 'message-queues-operational-models-features-and-comparative-analysis', 'Message Queues: Operational Models, Features, and Comparative Analysis', 'A comparison of message-queue models and features for reliable, decoupled communication between independently deployable microservices.', 'https://medium.com/@nikoo.asadnejad.work/message-queues-operational-models-features-and-comparative-analysis-e5b0299cc47b', '', '{}'::jsonb, '{"Tags":[]}'::jsonb, 'Normal', 'Published', '2024-11-21', 31, NULL);
        changed := true;
    END IF;

    IF NOT EXISTS (SELECT 1 FROM cheat_sheets) THEN
        INSERT INTO cheat_sheets (id, version, created_at, updated_at, slug, title, short_title, description, repository_url, source_commit, body_markdown, accent, display_order, status) VALUES
            ('1eeb14df-9339-5d71-8d2e-abdb0319b3f4', 1, now(), now(), 'linux', 'Linux Commands Cheat Sheet', 'Linux', 'A field guide to navigation, permissions, processes, systemd, networking, SSH, monitoring, the kernel, and boot management.', 'https://github.com/Nikoo-Asadnejad/Linux-Commands-Cheat-Sheet', '1d3c081578637b107b5c6c427b034066d500e19f', '# Linux-Commands-Cheat-Sheet

A collection of common Linux commands for system navigation, file management, networking, and more.

## Table of Contents
1. [Basic Commands](#basic-commands)
2. [Operators](#operators)
3. [File and Directory Management](#file-and-directory-management)
4. [File Permissions](#file-permissions)
5. [Screen](#screen)
6. [Shutdown and Sleep](#shutdown_and_sleep)
7. [User Management](#user-management)
8. [Package Management](#package-management)
9. [Cron Jobs and Scheduling](#cron-jobs-and-scheduling)
10. [Process Management](#process-management)
11. [System Monitoring](#system-monitoring)
12. [Systemd Management](systemd-management)
13. [Networking](#networking)
14. [SSH Management](#ssh-management)
15. [Mail Management](mail-management)
16. [Kernel and Modules Management](#kernel-and-modules-management)
17. [Boot, Bootloader (GRUB), and EFI Firmware](#boot-bootloader-grub-and-efi-firmware)

---

## Basic Commands

| Command            | Description                         |
|--------------------|-------------------------------------|
| `pwd`              | Print the current working directory |
| `ls`               | List files in the directory         |
| `cd <directory>`   | Change directory                    |
| `whoami`           | Display current user                |
| `echo <text>`      | Print text to terminal              |
| `history`          | Show command history                |

---

### System Information

| Command                                      | Description                                                                 |
|----------------------------------------------|-----------------------------------------------------------------------------|
| `uname -a`                                   | Display detailed system information (kernel, hostname, etc.)                |
| `uname -r`                                   | Show the kernel version                                                     |
| `hostname`                                   | Show or set the system hostname                                             |
| `hostnamectl`                                | Display or set the system''s hostname and related settings                   |
| `uptime`                                     | Show how long the system has been running and system load                   |
| `whoami`                                     | Display the current user                                                    |
| `id`                                         | Show the current user’s ID and group information                            |
| `who`                                        | Show who is currently logged into the system                                |
| `w`                                          | Display who is logged in and what they are doing                            |
| `date`                                       | Show or set the system date and time                                        |
| `cal`                                        | Display a calendar for the current month                                    |
| `df -h`                                      | Show disk space usage in human-readable format                              |
| `du -h <directory>`                          | Display the disk usage of files and directories in human-readable format    |
| `du -sh <directory>`                         | Display the total size of a directory                                       |
| `top`                                        | Display real-time system resource usage and processes                       |
| `free -h`                                    | Show memory usage in human-readable format                                  |
| `lscpu`                                      | Display CPU architecture information                                        |
| `lsblk`                                      | List information about block devices (disks, partitions)                    |
| `dmesg`                                      | Display messages from the kernel ring buffer                                |
| `lsusb`                                      | List information about USB devices                                          |
| `lspci`                                      | List information about PCI devices                                          |
| `uptime`                                     | Display the system’s uptime and load averages                               |
| `last`                                       | Show the last logins of users                                               |
| `uname -m`                                   | Show the machine hardware name (e.g., x86_64)                               |

---

## Operators

| Operator        | Description                                                                 |
|-----------------|-----------------------------------------------------------------------------|
| `|` (Pipe)      | Pass the output of one command as input to another command (`ls | grep txt`) |
| `>`             | Redirect output to a file, overwriting the file if it exists (`echo "Hello" > file.txt`) |
| `>>`            | Redirect output to a file, appending if the file exists (`echo "Hello" >> file.txt`) |
| `<`             | Redirect input from a file to a command (`sort < file.txt`)                 |
| `2>`            | Redirect error output to a file (`command 2> error.log`)                    |
| `2>&1`          | Redirect error output to standard output (`command > file.txt 2>&1`)        |
| `&`             | Run a command in the background (`command &`)                               |
| `&&`            | Run the next command only if the previous command succeeds (`command1 && command2`) |
| `||`            | Run the next command only if the previous command fails (`command1 || command2`) |
| `;`             | Run multiple commands in sequence (`command1; command2; command3`)          |
| `$(command)`    | Command substitution: use the output of a command as an argument (`echo $(date)`) |
| `&>`            | Redirect both standard output and error output to a file (`command &> output.log`) |

___

## File and Directory Management

| Command                                      | Description                                                                 |
|----------------------------------------------|-----------------------------------------------------------------------------|
| `ls`                                         | List files and directories in the current directory                         |
| `ls -l`                                      | List files and directories with detailed information                        |
| `ls -a`                                      | List all files, including hidden files                                      |
| `cd <directory>`                             | Change to a specific directory                                              |
| `cd ..`                                      | Move up one directory level                                                 |
| `pwd`                                        | Display the current working directory                                       |
| `mkdir <directory>`                          | Create a new directory                                                      |
| `rmdir <directory>`                          | Remove an empty directory                                                   |
| `rm <file>`                                  | Delete a file                                                               |
| `rm -r <directory>`                          | Remove a directory and its contents recursively                             |
| `rm -rf <directory>`                         | Forcefully remove a directory and its contents                              |
| `cp <source> <destination>`                  | Copy files or directories                                                   |
| `cp -r <source-directory> <destination>`     | Copy directories recursively                                                |
| `mv <source> <destination>`                  | Move or rename files and directories                                        |
| `touch <file>`                               | Create an empty file or update the timestamp of an existing file            |
| `ln -s <target> <link>`                      | Create a symbolic link (soft link)                                          |
| `ln <target> <link>`                         | Create a hard link                                                          |
| `cat <file>`                                 | Display the contents of a file                                              |
| `less <file>`                                | View the contents of a file page by page                                    |
| `more <file>`                                | View the contents of a file page by page (older than `less`)                |
| `head <file>`                                | Display the first 10 lines of a file                                        |
| `tail <file>`                                | Display the last 10 lines of a file                                         |
| `tail -f <file>`                             | Display the contents of a file in real-time (follow the file as it grows)   |
| `find <directory> -name <filename>`          | Search for a file or directory by name                                      |
| `find <directory> -type d -name <dirname>`   | Find directories matching a specific name                                   |
| `find <directory> -type f -name <filename>`  | Find files matching a specific name                                         |
| `grep "<pattern>" <file>`                    | Search for a specific pattern in a file                                     |
| `grep -r "<pattern>" <directory>`            | Search for a pattern recursively in a directory                             |

---

## File Permissions

| Command                                      | Description                                                                 |
|----------------------------------------------|-----------------------------------------------------------------------------|
| `ls -l`                                      | List files and show their permissions, owner, and group                     |
| `chmod <permissions> <file>`                 | Change the permissions of a file or directory                               |
| `chmod 644 <file>`                           | Set read/write for owner and read-only for group and others                 |
| `chmod 755 <directory>`                      | Set read/write/execute for owner, read/execute for group and others         |
| `chown <owner>:<group> <file>`               | Change the owner and group of a file or directory                           |
| `chown <owner> <file>`                       | Change the owner of a file                                                  |
| `chgrp <group> <file>`                       | Change the group of a file                                                  |

---

## Screen

| Command                      | Description                                         |
|------------------------------|-----------------------------------------------------|
| `screen`                     | Start a new screen session                          |
| `screen -S <session_name>`    | Start a new screen session with a custom name       |
| `screen -ls`                 | List all active screen sessions                     |
| `screen -r <session_id>`      | Reattach to a detached screen session               |
| `Ctrl + a + d`               | Detach from the current screen session               |
| `screen -X -S <session_id> quit` | Force quit a screen session                     |
| `Ctrl + a + k`               | Kill the current screen                             |
| `screen -x <session_id>`      | Attach to a running session shared by multiple users|
| `Ctrl + a + n`               | Switch to the next window in the screen session      |
| `Ctrl + a + p`               | Switch to the previous window in the screen session  |
| `Ctrl + a + c`               | Create a new window in the current screen session    |
| `Ctrl + a + "`               | List all windows in the current session              |

___

## Shutdown and Sleep

| Command                      | Description                                           |
|------------------------------|-------------------------------------------------------|
| `shutdown now`               | Shut down the system immediately                      |
| `shutdown -h now`            | Halt the system immediately                           |
| `shutdown -r now`            | Restart the system immediately                        |
| `shutdown -h +<time>`        | Schedule shutdown after a specified time (e.g., `+10` for 10 minutes) |
| `shutdown -c`                | Cancel a scheduled shutdown                           |
| `reboot`                     | Reboot the system                                     |
| `halt`                       | Halt the system without powering it off               |
| `systemctl poweroff`         | Power off the system                                  |
| `systemctl reboot`           | Reboot the system                                     |
| `systemctl suspend`          | Suspend the system (sleep mode)                       |
| `systemctl hibernate`        | Hibernate the system                                  |
| `systemctl hybrid-sleep`     | Hibernate and suspend the system                      |
| `pm-suspend`                 | Suspend the system (if `pm-utils` is installed)       |
| `pm-hibernate`               | Hibernate the system (if `pm-utils` is installed)     |
| `pm-suspend-hybrid`          | Hibernate and suspend the system (if `pm-utils` is installed) |

___

## User Management

| Command                                      | Description                                                       |
|----------------------------------------------|-------------------------------------------------------------------|
| `adduser <username>`                         | Create a new user with home directory and default shell            |
| `useradd <username>`                         | Create a new user (minimal setup, no home directory by default)    |
| `userdel <username>`                         | Delete a user account                                              |
| `userdel -r <username>`                      | Delete a user account and their home directory                     |
| `passwd <username>`                          | Change the password for a user                                     |
| `chage -l <username>`                        | Display password aging information for a user                      |
| `usermod -aG <groupname> <username>`         | Add a user to a group                                              |
| `groups <username>`                          | List groups a user is part of                                      |
| `id <username>`                              | Show user ID (UID), group ID (GID), and other group memberships    |
| `deluser <username>`                         | Remove a user from the system                                      |
| `deluser <username> <groupname>`             | Remove a user from a specific group                                |
| `sudo <command>`                             | Execute a command as the superuser                                 |
| `su <username>`                              | Switch to another user account (requires that user''s password)     |
| `who`                                        | Show who is logged in                                              |
| `whoami`                                     | Display the current logged-in user                                 |
| `last`                                       | Show last logins of users                                          |
| `w`                                          | Display who is logged in and what they are doing                   |
| `finger <username>`                          | Display detailed information about a user                          |
| `getent passwd`                              | Display all users in the system                                    |
| `vipw`                                       | Safely edit the `/etc/passwd` file (user accounts)                 |
| `visudo`                                     | Safely edit the `/etc/sudoers` file                                |
| `chown <owner>:<group> <file>`               | Change ownership of a file                                         |
| `chmod <permissions> <file>`                 | Change file permissions                                            |

---

### Group Management

| Command                                      | Description                                                       |
|----------------------------------------------|-------------------------------------------------------------------|
| `groupadd <groupname>`                       | Create a new group                                                 |
| `groupdel <groupname>`                       | Delete a group                                                     |
| `gpasswd -a <username> <groupname>`          | Add a user to a group (alternative to `usermod -aG`)               |
| `gpasswd -d <username> <groupname>`          | Remove a user from a group                                         |
| `newgrp <groupname>`                         | Switch to a new group for the current session                      |
| `groups <username>`                          | Display the groups a user belongs to                               |
| `getent group <groupname>`                   | Show group entry in `/etc/group`                                   |

---

### Account and Session Management

| Command                                      | Description                                                       |
|----------------------------------------------|-------------------------------------------------------------------|
| `chage -E <date> <username>`                 | Set an account expiration date for a user                          |
| `chage -M <days> <username>`                 | Set maximum number of days a password remains valid                |
| `chage -m <days> <username>`                 | Set minimum number of days before a password can be changed        |
| `chage -I <days> <username>`                 | Set the number of days after a password expires before an account is disabled |
| `faillog -u <username>`                      | Show login failure statistics for a user                           |
| `faillog -r <username>`                      | Reset failed login count for a user                                |
| `lastlog`                                    | Show the last login of all users                                   |
| `pkill -u <username>`                        | Terminate all processes owned by a user                            |
| `passwd -l <username>`                       | Lock a user account (disallow login)                               |
| `passwd -u <username>`                       | Unlock a user account                                              |
| `nologin`                                    | Prevent a user from logging in by setting their shell to `/sbin/nologin` |

---

## Package Management

### Debian/Ubuntu

| Command                      | Description                                 |
|------------------------------|---------------------------------------------|
| `apt-get update`              | Update package list                         |
| `apt-get upgrade`             | Upgrade all installed packages              |
| `apt-get install <package>`   | Install a package                           |
| `apt-get remove <package>`    | Remove a package                            |

### Red Hat/CentOS

| Command                      | Description                                 |
|------------------------------|---------------------------------------------|
| `yum update`                  | Update package list                         |
| `yum install <package>`       | Install a package                           |
| `yum remove <package>`        | Remove a package                            |

---

## Cron Jobs and Scheduling

### Managing Cron Jobs

| Command                                      | Description                                                                 |
|----------------------------------------------|-----------------------------------------------------------------------------|
| `crontab -e`                                | Edit the current user''s crontab file                                      |
| `crontab -l`                                | List the current user''s cron jobs                                          |
| `crontab -r`                                | Remove the current user''s crontab file                                     |
| `sudo crontab -e -u <username>`            | Edit the crontab for a specified user                                      |
| `sudo crontab -l -u <username>`            | List the crontab for a specified user                                      |
| `sudo crontab -r -u <username>`            | Remove the crontab for a specified user                                    |

---

### Cron Job Syntax
Cron jobs are defined using the following syntax:
<p>* * * * * command_to_run</p>

#### Example Cron Job Entries

| Entry                                        | Description                                                                 |
|----------------------------------------------|-----------------------------------------------------------------------------|
| `0 5 * * * /path/to/script.sh`             | Run a script every day at 5:00 AM                                         |
| `*/15 * * * * /path/to/backup.sh`          | Run a backup script every 15 minutes                                       |
| `0 0 1 * * /path/to/report.sh`             | Run a report script at midnight on the first day of every month           |
| `30 2 * * 1 /path/to/cleanup.sh`           | Run a cleanup script every Monday at 2:30 AM                              |

---

### System-Wide Cron Jobs

System-wide cron jobs are configured in `/etc/crontab` and can also be found in the `/etc/cron.d/` directory.

### Scheduling with `at`

The `at` command is used to schedule one-time tasks.

| Command                                      | Description                                                                 |
|----------------------------------------------|-----------------------------------------------------------------------------|
| `at 10:00`                                  | Schedule a command to run at 10:00 AM (prompt for the command)            |
| `echo "command_to_run" | at 10:00`         | Schedule a command to run at 10:00 AM                                     |
| `atq`                                       | List scheduled jobs for the current user                                   |
| `atrm <job_number>`                         | Remove a scheduled job by its job number                                   |

---

## Process Management:

### Viewing Processes

| Command                                      | Description                                                                 |
|----------------------------------------------|-----------------------------------------------------------------------------|
| `ps aux`                                     | List all running processes in detail                                        |
| `ps -ef`                                     | List processes with full-format output                                      |
| `top`                                        | Show real-time system resource usage (CPU, memory, processes)               |
| `htop`                                       | Enhanced interactive process viewer (`htop` needs to be installed separately)|
| `pgrep <name>`                               | Find the PID(s) of a process by name                                        |
| `pidof <process>`                            | Find the PID of a running process                                           |
| `pstree`                                     | Display processes in a tree-like format                                     |

### Managing Processes

| Command                                      | Description                                                                 |
|----------------------------------------------|-----------------------------------------------------------------------------|
| `kill <PID>`                                 | Terminate a process by PID                                                  |
| `kill -9 <PID>`                              | Forcefully kill a process                                                   |
| `killall <name>`                             | Kill all processes by name                                                  |
| `pkill <name>`                               | Kill processes by name (supports regular expressions)                       |
| `bg`                                         | Resume a suspended job in the background                                    |
| `fg`                                         | Bring a background job to the foreground                                    |
| `jobs`                                       | List all background jobs in the current shell                               |
| `nice -n <priority> <command>`               | Start a process with a specified priority (lower value = higher priority)   |
| `renice <priority> <PID>`                    | Change the priority of a running process                                    |

### Monitoring Processes

| Command                                      | Description                                                                 |
|----------------------------------------------|-----------------------------------------------------------------------------|
| `top`                                        | Display real-time information about running processes and resource usage    |
| `htop`                                       | Interactive version of `top` (install separately with `sudo apt-get install htop`) |
| `uptime`                                     | Show how long the system has been running                                   |
| `free -m`                                    | Display system memory usage in megabytes                                    |
| `vmstat`                                     | Report virtual memory statistics                                            |
| `lsof`                                       | List open files by processes                                                |
| `strace -p <PID>`                            | Trace system calls made by a process                                        |
| `watch <command>`                            | Execute a command repeatedly and monitor its output in real-time            |

### Signals

Linux processes can be sent various signals to control their behavior.

| Signal    | Number  | Description                           |
|-----------|---------|---------------------------------------|
| `SIGHUP`  | 1       | Hangup, reload configuration          |
| `SIGINT`  | 2       | Interrupt from keyboard (Ctrl + C)    |
| `SIGKILL` | 9       | Kill signal, cannot be ignored        |
| `SIGTERM` | 15      | Termination signal                    |
| `SIGSTOP` | 19      | Stop process (cannot be ignored)      |
| `SIGCONT` | 18      | Continue a stopped process            |

---

### Background & Foreground Process Management

| Command                                      | Description                                                                 |
|----------------------------------------------|-----------------------------------------------------------------------------|
| `command &`                                  | Run a command in the background                                             |
| `bg`                                         | Resume a suspended job in the background                                    |
| `fg`                                         | Bring a background job to the foreground                                    |
| `jobs`                                       | List current jobs and their statuses                                        |
| `nohup <command> &`                          | Run a command immune to hangups, in the background                          |
| `disown <job>`                               | Remove a job from the job table, leaving it running                         |

---

### Process Ownership and Security

| Command                                      | Description                                                                 |
|----------------------------------------------|-----------------------------------------------------------------------------|
| `ps -u <username>`                           | List all processes belonging to a user                                      |
| `sudo -u <username> <command>`               | Run a command as a different user                                           |
| `chown <owner>:<group> <file>`               | Change ownership of files or directories                                    |
| `chmod <permissions> <file>`                 | Modify permissions for a file or directory                                  |
| `setfacl -m u:<user>:rwx <file>`             | Set file access control lists (ACLs) for a user on a file                   |
| `getfacl <file>`                             | View ACL permissions of a file                                              |

---

### Monitoring CPU and Memory Usage by Process

| Command                                      | Description                                                                 |
|----------------------------------------------|-----------------------------------------------------------------------------|
| `top`                                        | Display processes sorted by CPU usage                                       |
| `htop`                                       | Interactive real-time process viewer                                        |
| `ps -eo pid,ppid,cmd,%mem,%cpu --sort=-%cpu` | List processes sorted by CPU usage                                          |
| `ps -eo pid,ppid,cmd,%mem,%cpu --sort=-%mem` | List processes sorted by memory usage                                       |

---

## Systemd Management

**systemd** is the system and service manager for Linux operating systems. It is responsible for managing services, processes, and various units.

| Command                                      | Description                                                                 |
|----------------------------------------------|-----------------------------------------------------------------------------|
| `systemctl`                                  | Main command for managing systemd services and units                        |
| `systemctl status <service>`                 | Check the status of a service                                               |
| `systemctl start <service>`                  | Start a service                                                             |
| `systemctl stop <service>`                   | Stop a running service                                                      |
| `systemctl restart <service>`                | Restart a service                                                           |
| `systemctl reload <service>`                 | Reload the configuration of a service without restarting it                 |
| `systemctl enable <service>`                 | Enable a service to start on boot                                           |
| `systemctl disable <service>`                | Disable a service from starting on boot                                     |
| `systemctl is-enabled <service>`             | Check if a service is enabled to start at boot                              |
| `systemctl daemon-reload`                    | Reload systemd manager configuration files after changes                    |
| `systemctl list-units --type=service`        | List all systemd services                                                   |
| `systemctl list-units --failed`              | List failed services                                                        |
| `journalctl -u <service>`                    | View logs for a specific service                                            |
| `journalctl -xe`                             | View systemd logs with more details on errors                               |
| `systemctl mask <service>`                   | Completely disable a service, even if another service tries to start it     |
| `systemctl unmask <service>`                 | Re-enable a masked service                                                  |
| `systemctl show <service>`                   | Show detailed properties of a service                                       |
| `systemctl cat <service>`                    | View the unit file for a service                                            |
| `systemctl isolate <target>`                 | Switch to a specific system target (e.g., `multi-user.target`, `rescue.target`) |

### Systemd Unit Types

Systemd manages various types of units, not just services.

| Unit Type            | Description                                              |
|----------------------|----------------------------------------------------------|
| `.service`           | A system service (e.g., web servers, databases)           |
| `.socket`            | A socket for inter-process communication                  |
| `.device`            | A device unit exposed by the Linux kernel                 |
| `.mount`             | A file system mount point                                |
| `.automount`         | A mount point that is automatically mounted on access     |
| `.swap`              | A swap device or file                                     |
| `.target`            | A group of systemd units (e.g., `multi-user.target`)      |
| `.timer`             | A scheduling unit similar to cron jobs                    |

### Common Targets

| Command                                      | Description                                                                 |
|----------------------------------------------|-----------------------------------------------------------------------------|
| `systemctl get-default`                      | Show the current default target (e.g., multi-user, graphical)               |
| `systemctl set-default <target>`             | Set the default target (e.g., `multi-user.target`, `graphical.target`)      |
| `systemctl isolate <target>`                 | Switch the system to the specified target (e.g., `rescue.target`)           |

---

## Networking

### Network Interface Management

| Command                                      | Description                                                                 |
|----------------------------------------------|-----------------------------------------------------------------------------|
| `ip addr`                                    | Show all network interfaces and their IP addresses                          |
| `ip -a`                                      | Show all network interfaces and their IP addresses                          |
| `ip addr show <interface>`                   | Display information about a specific network interface                      |
| `ip link set <interface> up`                 | Bring a network interface up                                                |
| `ip link set <interface> down`               | Bring a network interface down                                              |
| `ifconfig`                                   | Display or configure network interface (older command, use `ip` for new systems) |
| `ifconfig <interface>`                       | Show details about a specific network interface                             |
| `ifdown <interface>`                         | Take a network interface down (Debian-based systems)                        |
| `ifup <interface>`                           | Bring a network interface up (Debian-based systems)                         |
| `ethtool <interface>`                        | Display or change Ethernet device settings                                  |
| `ip route`                                   | Display or manipulate the routing table                                     |
| `ip route add <destination> via <gateway>`   | Add a new route to the routing table                                        |
| `ip route del <destination>`                 | Remove a route from the routing table                                       |
| `hostname`                                   | Show or set the system’s hostname                                           |
| `hostname -I`                                | Display all IP addresses of the host                                        |
| `nmcli dev show <interface>`                 | Display the connection status of a specific network interface (NetworkManager) |
| `nmcli device status`                        | Show status of all network interfaces (NetworkManager)                      |
| `nmcli connection show`                      | Display saved network connections (NetworkManager)                          |
| `nmcli connection up <connection-name>`      | Bring up a specific network connection (NetworkManager)                     |
| `nmcli connection down <connection-name>`    | Bring down a specific network connection (NetworkManager)                   |
| `sudo nmcli connection reload`               | Reload connection                                                           |
| `nmtui`                                      | Text-based user interface for managing network connections                  |
| `sudo systemctl restart NetworkManager`      | Apply configs                                                               |
| `sudo nmtui`                                 |  Ui for managing network in RHel                                            |
| `cat /etc/sysconfig/network-scripts/ifcfg-eth160` | ip configs in redhat                                                   |

---

### DNS Management

| Command                                      | Description                                                                 |
|----------------------------------------------|-----------------------------------------------------------------------------|
| `dig <domain>`                               | Query DNS information for a domain                                          |
| `dig +short <domain>`                        | Get the short output (e.g., only the IP address)                            |
| `dig @<nameserver> <domain>`                 | Query a specific DNS server for domain resolution                           |
| `nslookup <domain>`                          | Query DNS information for a domain                                          |
| `host <domain>`                              | Perform DNS lookup and reverse lookup                                       |
| `systemd-resolve --status`                   | Show DNS resolution status (systemd-resolved)                               |
| `resolvectl query <domain>`                  | Query DNS using systemd-resolved                                            |
| `cat /etc/resolv.conf`                       | Display DNS server configuration                                            |

---

### Network Troubleshooting

| Command                                      | Description                                                                 |
|----------------------------------------------|-----------------------------------------------------------------------------|
| `ping <host>`                                | Check connectivity to a host                                                |
| `ping -c <count> <host>`                     | Send a specific number of ICMP echo requests to a host                      |
| `ping6 <host>`                               | Send an ICMP echo request to a host using IPv6                              |
| `traceroute <host>`                          | Trace the path packets take to reach a host                                 |
| `tracepath <host>`                           | Similar to traceroute, but does not require superuser privileges            |
| `mtr <host>`                                 | Combines `ping` and `traceroute` to provide continuous network analysis     |
| `netstat -tuln`                              | Show listening ports and services                                           |
| `ss -tuln`                                   | Show listening sockets (more modern than `netstat`)                         |
| `nc -zv <host> <port>`                       | Check if a specific port is open on a host (TCP/UDP connection test)        |
| `nc -l <port>`                               | Open a port and listen for incoming connections                             |
| `telnet <host> <port>`                       | Check TCP connectivity to a host and port                                   |
| `curl <url>`                                 | Perform a basic HTTP request and display the response                       |
| `curl -I <url>`                              | Display HTTP headers for a URL                                              |
| `curl -O <url>`                              | Download a file from a URL                                                  |
| `wget <url>`                                 | Download files from the web using HTTP, HTTPS, or FTP                       |
| `arp -a`                                     | Display the system''s ARP table (shows MAC to IP mappings)                   |
| `tcpdump`                                    | Capture and analyze network traffic                                         |
| `tcpdump -i <interface>`                     | Capture packets on a specific network interface                             |
| `tcpdump -nn -X port <port>`                 | Capture packets on a port and display the packet contents in hexadecimal    |

---

### Firewall Management (iptables and firewalld)

| Command                                      | Description                                                                 |
|----------------------------------------------|-----------------------------------------------------------------------------|
| `iptables -L`                                | List all firewall rules                                                     |
| `iptables -A <chain> -p <protocol> --dport <port> -j <target>` | Add a rule to a chain (e.g., ACCEPT, DROP)                                 |
| `iptables -D <chain> <rule-number>`          | Delete a specific rule from a chain                                         |
| `iptables -F`                                | Flush (delete) all firewall rules                                           |
| `firewall-cmd --list-all`                    | List all active firewalld rules (CentOS, Fedora)                            |
| `firewall-cmd --add-service=<service>`       | Temporarily allow a service through the firewall                            |
| `firewall-cmd --permanent --add-service=<service>` | Permanently allow a service through the firewall                         |
| `firewall-cmd --remove-service=<service>`    | Remove a service from the firewall                                          |
| `ufw status`                                 | Display the status of UFW (Uncomplicated Firewall) (Ubuntu)                 |
| `ufw enable`                                 | Enable UFW                                                                  |
| `ufw disable`                                | Disable UFW                                                                 |
| `ufw allow <port>/<protocol>`                | Allow traffic on a port (e.g., `ufw allow 22/tcp`)                          |
| `ufw deny <port>/<protocol>`                 | Deny traffic on a port                                                      |

---

### Network File Transfer

| Command                                      | Description                                                                 |
|----------------------------------------------|-----------------------------------------------------------------------------|
| `scp <source> <user>@<host>:<destination>`   | Securely copy files to a remote host                                        |
| `scp <user>@<host>:<source> <destination>`   | Securely copy files from a remote host                                      |
| `rsync -avz <source> <user>@<host>:<destination>` | Synchronize files between local and remote hosts                         |
| `rsync -avz <user>@<host>:<source> <destination>` | Synchronize files from remote to local                                    |
| `sftp <user>@<host>`                         | Start a secure file transfer session                                       |
| `ftp <host>`                                 | Start an FTP session (unencrypted)                                         |

---

### SSH and Remote Connections

| Command                                      | Description                                                                 |
|----------------------------------------------|-----------------------------------------------------------------------------|
| `ssh <user>@<host>`                          | Connect to a remote host via SSH                                            |
| `ssh -i <keyfile> <user>@<host>`             | Connect to a remote host using a specific private key                       |
| `ssh -L <local-port>:<remote-host>:<remote-port> <user>@<host>` | Create an SSH tunnel with port forwarding                                |
| `ssh-copy-id <user>@<host>`                  | Copy local SSH key to a remote host to enable passwordless login            |
| `scp <user>@<host>:<source> <destination>`   | Securely copy files between local and remote hosts                          |
| `sftp <user>@<host>`                         | Securely transfer files to/from a remote host using SFTP                    |
| `tmux`                                       | Start a terminal multiplexer session (maintain SSH sessions)                |
| `screen`                                     | Start a screen session (maintain SSH sessions)                              |

## System Monitoring

This section provides commands for monitoring system performance, processes, CPU, memory, disk I/O, and network activity.

### General System Monitoring

| Command                                      | Description                                                                 |
|----------------------------------------------|-----------------------------------------------------------------------------|
| `top`                                        | Real-time view of CPU and memory usage by processes                         |
| `htop`                                       | Enhanced, interactive version of `top` with additional features (may require installation) |
| `vmstat`                                     | Report virtual memory statistics, including processes, memory, paging, block I/O, and CPU activity |
| `glances`                                    | Comprehensive system monitoring tool (requires installation)                |
| `uptime`                                     | Show how long the system has been running and system load                   |
| `watch <command>`                            | Run a command repeatedly at regular intervals and display the output live   |

---

### CPU Monitoring

| Command                                      | Description                                                                 |
|----------------------------------------------|-----------------------------------------------------------------------------|
| `mpstat`                                     | Display CPU usage per core (from `sysstat` package)                         |
| `sar`                                        | Collect, report, and save system activity information (including CPU, memory, I/O, etc.) |
| `lscpu`                                      | Display CPU architecture information (model, cores, speed)                  |
| `cat /proc/cpuinfo`                          | Display detailed CPU information                                            |
| `iostat`                                     | CPU and I/O statistics, part of the `sysstat` package                       |

---

### Memory Monitoring

| Command                                      | Description                                                                 |
|----------------------------------------------|-----------------------------------------------------------------------------|
| `free -h`                                    | Display memory usage in human-readable format (total, used, free, swap)     |
| `vmstat -s`                                  | Memory and swap statistics in a detailed format                             |
| `cat /proc/meminfo`                          | View detailed memory statistics                                             |
| `watch free -h`                              | Monitor memory usage in real-time                                           |
| `dmidecode --type memory`                    | Display detailed information about installed memory (requires root)         |

---

### Disk Usage and I/O Monitoring

| Command                                      | Description                                                                 |
|----------------------------------------------|-----------------------------------------------------------------------------|
| `df -h`                                      | Display disk space usage in human-readable format                           |
| `du -sh <directory>`                         | Display the total size of a directory in human-readable format              |
| `iostat`                                     | Show disk I/O and CPU usage statistics (from `sysstat` package)             |
| `iotop`                                      | Display real-time disk I/O usage by processes (requires installation)       |
| `dstat`                                      | Comprehensive resource statistics (including disk I/O)                      |
| `lsblk`                                      | List block devices, partitions, and file systems                            |
| `blkid`                                      | Display block device attributes such as UUIDs and file system types         |
| `df -i`                                      | Show inode usage for file systems                                           |
| `du -ah <directory>`                         | Show disk usage for all files and directories                               |
| `hdparm -t /dev/sda`                         | Test read speed of a disk (may require installation)                        |

---

### Process Monitoring

| Command                                      | Description                                                                 |
|----------------------------------------------|-----------------------------------------------------------------------------|
| `ps aux`                                     | List all running processes with detailed information                        |
| `pgrep <process-name>`                       | Search for a running process by name                                        |
| `pidof <process-name>`                       | Find the process ID (PID) of a running process                              |
| `pstree`                                     | Show processes in a tree-like format                                        |
| `kill <PID>`                                 | Send a signal to terminate a process using its PID                          |
| `killall <process-name>`                     | Terminate all processes matching a specific name                            |
| `pkill <process-name>`                       | Send a signal to processes based on name and other attributes               |
| `renice <priority> <PID>`                    | Change the priority of a running process                                    |
| `strace -p <PID>`                            | Trace system calls and signals for a specific process                       |
| `lsof`                                       | List open files by processes                                                |
| `lsof -i :<port>`                            | List processes using a specific network port                                |
| `nice -n <priority> <command>`               | Start a command with a specified priority                                   |

---

### Network Monitoring

| Command                                      | Description                                                                 |
|----------------------------------------------|-----------------------------------------------------------------------------|
| `netstat -tuln`                              | Show listening ports and their associated services                          |
| `ss -tuln`                                   | More modern version of `netstat`, shows listening ports                     |
| `iftop`                                      | Display real-time network bandwidth usage (requires installation)           |
| `nload`                                      | Show incoming and outgoing network traffic (requires installation)          |
| `tcpdump -i <interface>`                     | Capture and display network packets on a specific interface                 |
| `iptraf-ng`                                  | Real-time network traffic monitoring (requires installation)                |
| `ping <hostname/IP>`                         | Test network connectivity by sending ICMP echo requests                     |
| `traceroute <hostname/IP>`                   | Trace the path packets take to reach a network host                         |
| `ss -s`                                      | Show detailed socket statistics                                             |
| `arp -a`                                     | Display the system''s ARP table (address resolution protocol)                |
| `dig <hostname>`                             | Query DNS servers for information about a hostname                          |
| `host <hostname>`                            | Perform DNS lookup for a domain or IP address                               |
| `nslookup <hostname>`                        | Query DNS to resolve a hostname to an IP address                            |
| `mtr <hostname>`                             | Network diagnostic tool combining `ping` and `traceroute` (requires installation) |

---

### Miscellaneous System Monitoring

| Command                                      | Description                                                                 |
|----------------------------------------------|-----------------------------------------------------------------------------|
| `uptime`                                     | Show how long the system has been running and the current load average      |
| `last`                                       | Show the last logins of users on the system                                 |
| `sar`                                        | Collect and display system activity statistics (CPU, memory, I/O, network)  |
| `dstat`                                      | Tool for generating detailed performance and resource statistics            |
| `vmstat`                                     | Report information about processes, memory, paging, and I/O                 |
| `iostat -x`                                  | Show extended I/O statistics, including disk utilization                    |
| `tload`                                      | Show a graphical representation of system load in the terminal              |
| `uptime`                                     | Display system uptime and load averages                                     |
| `w`                                          | Show who is logged in and what they are doing                               |
| `who`                                        | Show who is logged in to the system                                         |


## SSH Management

SSH (Secure Shell) is a protocol used for securely accessing remote machines over a network. This section covers commands for managing SSH connections, keys, and configuration.

### Basic SSH Commands

| Command                                      | Description                                                                 |
|----------------------------------------------|-----------------------------------------------------------------------------|
| `ssh <user>@<host>`                          | Connect to a remote host as a specified user                               |
| `ssh -p <port> <user>@<host>`               | Connect to a remote host on a specific port                                |
| `ssh -i <keyfile> <user>@<host>`            | Connect using a specific private key file                                   |
| `ssh -L <local_port>:<remote_host>:<remote_port> <user>@<host>` | Create an SSH tunnel for local port forwarding                              |
| `ssh -R <remote_port>:<local_host>:<local_port> <user>@<host>` | Create an SSH tunnel for remote port forwarding                             |
| `ssh -D <local_port> <user>@<host>`         | Set up a SOCKS proxy on the specified local port                           |
| `scp <file> <user>@<host>:<remote_path>`    | Copy a file to a remote host using SSH                                    |
| `scp <user>@<host>:<remote_path> <local_path>` | Copy a file from a remote host to the local machine                       |
| `rsync -avz -e "ssh -p <port>" <source> <user>@<host>:<destination>` | Sync files with a remote host over SSH                                    |

---

### SSH Key Management

SSH keys provide a secure way to authenticate without using passwords.

| Command                                      | Description                                                                 |
|----------------------------------------------|-----------------------------------------------------------------------------|
| `ssh-keygen -t rsa -b 4096 -C "your_email@example.com"` | Generate a new SSH key pair (RSA, 4096 bits)                               |
| `ssh-add <keyfile>`                         | Add a private key to the SSH authentication agent                          |
| `ssh-copy-id <user>@<host>`                  | Install your public key on a remote host for passwordless authentication    |
| `cat ~/.ssh/id_rsa.pub`                     | Display your public key for sharing                                        |
| `ssh-agent bash`                            | Start a new shell with the SSH agent running                               |
| `ssh-keygen -R <host>`                       | Remove the specified host from the known_hosts file                        |
| `ssh -Q key`                                 | List supported key types                                                  |

---

### Common SSH Configuration Options

| Option                                       | Description                                                                 |
|----------------------------------------------|-----------------------------------------------------------------------------|
| `Host <name>`                               | Alias for a host configuration                                             |
| `HostName <hostname>`                       | Actual hostname or IP address to connect to                                |
| `User <username>`                           | Default username to log in as                                             |
| `Port <port_number>`                        | Port to connect to (default is 22)                                        |
| `IdentityFile <path>`                       | Path to the private key file for authentication                            |
| `ForwardAgent yes`                          | Enable SSH agent forwarding                                                |
| `StrictHostKeyChecking no`                  | Disable host key verification (not recommended for security)              |

---

### SSH Key Management for Users

| Command                                      | Description                                                       |
|----------------------------------------------|-------------------------------------------------------------------|
| `ssh-keygen`                                 | Generate a new SSH key pair                                        |
| `ssh-copy-id <username>@<host>`              | Copy SSH key to a remote host for passwordless login               |
| `cat ~/.ssh/id_rsa.pub >> ~/.ssh/authorized_keys` | Manually add SSH public key for user authentication            |
| `chmod 600 ~/.ssh/authorized_keys`           | Set correct permissions for SSH authorized keys                    |

---

### SSH Security Best Practices

| Best Practice                                 | Description                                                                 |
|-----------------------------------------------|-----------------------------------------------------------------------------|
| Use SSH keys instead of passwords             | SSH keys provide better security than passwords.                           |
| Disable root login                            | Prevent direct SSH login as root by editing `/etc/ssh/sshd_config`:      |
|                                               | ```plaintext                                                               |
| PermitRootLogin no                            |
| ```                                          |
| Use strong passphrases for SSH keys          | Protect private keys with strong passphrases.                              |
| Change the default SSH port                   | Edit `/etc/ssh/sshd_config` and change `Port 22` to another port.        |
| Enable two-factor authentication               | Add an extra layer of security with 2FA using tools like `Google Authenticator`. |

---

### SSH Configuration

The SSH client can be configured using the `~/.ssh/config` file for convenience and ease of use.

#### Example SSH Configurations

```plaintext
# Default settings
Host *
    User your_username
    Port 22
    IdentityFile ~/.ssh/id_rsa

# Specific host configuration
Host myserver
    HostName myserver.example.com
    User myuser
    Port 2222
    IdentityFile ~/.ssh/myserver_id_rsa
```

## Mail Management

### Sending Mail

| Command                                      | Description                                                                 |
|----------------------------------------------|-----------------------------------------------------------------------------|
| `mail <recipient>`                           | Open the mail client to send an email                                      |
| `echo "Email body" | mail -s "Subject" <recipient>` | Send an email with a subject from the command line                      |
| `sendmail <recipient>`                       | Send an email using the sendmail command                                   |
| `mailx -s "Subject" <recipient> < <file>`   | Send the contents of a file as the body of the email                       |
| `mutt -s "Subject" <recipient> < <file>`    | Send an email with a subject using mutt                                    |
| `ssmtp <recipient>`                          | Send an email using ssmtp (simple SMTP client)                            |
| `mail -c <cc_recipient>`                    | Send a carbon copy (CC) of the email to another recipient                  |
| `mail -b <bcc_recipient>`                   | Send a blind carbon copy (BCC) of the email to another recipient           |

---

### Common Mail Services

| Service                                      | Description                                                                 |
|----------------------------------------------|-----------------------------------------------------------------------------|
| `postfix`                                   | A widely used mail transfer agent (MTA)                                   |
| `sendmail`                                  | A traditional mail transfer agent, often used for sending mail            |
| `exim`                                      | Another popular mail transfer agent                                        |
| `ssmtp`                                     | A simple utility to send emails via SMTP                                   |
| `mutt`                                      | A text-based email client for Unix                                         |
| `mailx`                                     | An enhanced version of the mail command                                    |

---

### Mail Troubleshooting

| Command                                      | Description                                                                 |
|----------------------------------------------|-----------------------------------------------------------------------------|
| `tail -f /var/log/mail.log`                 | Monitor mail logs for sending issues (Debian/Ubuntu)                      |
| `grep "error" /var/log/mail.log`            | Search for errors in the mail log                                          |
| `mailq`                                     | View the mail queue                                                       |
| `sendmail -bv <recipient>`                  | Verify if an email can be sent to a recipient                             |

### Mail Configuration

Configuration files for mail services can typically be found in `/etc/mail/` or `/etc/`.

#### Example `/etc/ssmtp/ssmtp.conf` Configuration

```plaintext
root=postmaster
mailhub=smtp.example.com:587
AuthUser=username
AuthPass=password
UseSTARTTLS=YES
```

## Kernel and Modules Management

This section provides commands for managing the Linux kernel and its modules, including loading, unloading, and querying kernel modules.

### Kernel Information

| Command                                      | Description                                                                 |
|----------------------------------------------|-----------------------------------------------------------------------------|
| `uname -r`                                   | Display the current kernel version                                          |
| `uname -a`                                   | Display all system information, including the kernel version                |
| `hostnamectl`                                | Show information about the host, including kernel version                   |
| `cat /proc/version`                          | Display kernel version information from the `/proc` filesystem              |
| `dmesg`                                      | Display boot and kernel log messages                                        |
| `dmesg | grep <keyword>`                     | Filter kernel messages for specific keywords                                |
| `ls /boot/`                                  | List the files related to the kernel, including kernel images               |

---

### Kernel Module Management

| Command                                      | Description                                                                 |
|----------------------------------------------|-----------------------------------------------------------------------------|
| `lsmod`                                      | List currently loaded kernel modules                                        |
| `modinfo <module_name>`                      | Display detailed information about a specific kernel module                 |
| `modprobe <module_name>`                     | Load a kernel module into the running kernel                                |
| `modprobe -r <module_name>`                  | Remove a kernel module from the running kernel                              |
| `insmod <path_to_module>`                    | Insert a module into the kernel (requires the full path to the module file) |
| `rmmod <module_name>`                        | Remove a kernel module                                                      |
| `depmod -a`                                  | Generate a list of module dependencies                                      |
| `modprobe --show-depends <module_name>`      | Show module dependencies before loading it                                  |
| `ls /lib/modules/$(uname -r)/kernel/`        | List the kernel modules available for the current kernel                    |

---

### Kernel Parameters Management

| Command                                      | Description                                                                 |
|----------------------------------------------|-----------------------------------------------------------------------------|
| `sysctl -a`                                  | Display all kernel parameters (sysctl settings)                             |
| `sysctl <parameter>`                         | View the current value of a specific kernel parameter                       |
| `sysctl -w <parameter>=<value>`              | Set the value of a kernel parameter at runtime                              |
| `cat /proc/sys/<parameter>`                  | View a kernel parameter''s current value directly from the `/proc` filesystem|
| `echo <value> > /proc/sys/<parameter>`       | Temporarily change a kernel parameter (until reboot)                        |
| `nano /etc/sysctl.conf`                      | Edit the sysctl configuration file to apply kernel parameter changes permanently |
| `sysctl -p`                                  | Reload sysctl settings from the configuration file                          |

---

### Kernel Boot Parameters

| Command                                      | Description                                                                 |
|----------------------------------------------|-----------------------------------------------------------------------------|
| `cat /proc/cmdline`                          | Show the kernel parameters passed at boot time                              |
| `nano /etc/default/grub`                     | Edit GRUB configuration to permanently modify kernel boot parameters        |
| `grub-mkconfig -o /boot/grub/grub.cfg`       | Rebuild the GRUB configuration file after making changes                    |
| `update-grub`                                | Update GRUB to apply boot configuration changes                             |

---

### Rebuilding the Initramfs

| Command                                      | Description                                                                 |
|----------------------------------------------|-----------------------------------------------------------------------------|
| `mkinitcpio -p linux`                        | Rebuild the initramfs for Arch-based systems                                |
| `update-initramfs -u`                        | Update the initramfs for the current kernel (Debian/Ubuntu)                 |
| `dracut -f`                                  | Regenerate initramfs on systems using Dracut                                |

---

### Kernel Upgrade and Management

| Command                                      | Description                                                                 |
|----------------------------------------------|-----------------------------------------------------------------------------|
| `apt-cache search linux-image`               | Search for available kernel versions (Debian/Ubuntu)                        |
| `apt install linux-image-<version>`          | Install a specific kernel version (Debian/Ubuntu)                           |
| `dnf list kernel`                            | List available kernel versions (Fedora)                                     |
| `dnf install kernel-<version>`               | Install a specific kernel version (Fedora)                                  |
| `yum update kernel`                          | Update the kernel to the latest version (CentOS/Red Hat)                    |
| `grubby --default-kernel`                    | Show the default kernel used at boot time                                   |
| `grubby --set-default /boot/vmlinuz-<version>`| Set a specific kernel as the default for booting (RHEL/CentOS)              |
| `reboot`                                     | Reboot the system to load the newly installed kernel                        |

---

### Kernel Compilation (Advanced)

| Command                                      | Description                                                                 |
|----------------------------------------------|-----------------------------------------------------------------------------|
| `make menuconfig`                            | Configure kernel options before compiling                                   |
| `make -j$(nproc)`                            | Compile the kernel using all available CPU cores                            |
| `make modules_install`                       | Install compiled kernel modules                                             |
| `make install`                               | Install the compiled kernel                                                 |
| `make mrproper`                              | Clean up all kernel build files and configurations                          |
| `cp /boot/config-$(uname -r) .config`        | Copy the current kernel config file as a base for compiling                 |

---

## Boot, Bootloader (GRUB), and EFI Firmware

This section covers commands related to system boot, managing the GRUB bootloader, and working with EFI/UEFI firmware.

---

### GRUB Bootloader Management

GRUB (GRand Unified Bootloader) is the default bootloader for many Linux distributions, and it manages which kernel or operating system to boot.

#### Common GRUB Commands

| Command                                      | Description                                                                 |
|----------------------------------------------|-----------------------------------------------------------------------------|
| `grub-install /dev/sda`                      | Install GRUB bootloader on the specified disk (e.g., `/dev/sda`)            |
| `grub-mkconfig -o /boot/grub/grub.cfg`       | Generate the GRUB configuration file (run after installing or updating GRUB)|
| `update-grub`                                | Update GRUB configuration (Debian/Ubuntu)                                   |
| `grub-set-default <entry>`                   | Set the default boot entry by specifying the menu entry index or title      |
| `grub-reboot <entry>`                        | Reboot the system into a specific GRUB entry once                           |
| `grub-editenv list`                          | List the saved GRUB environment variables                                   |
| `grub2-mkconfig -o /boot/grub2/grub.cfg`     | Generate GRUB configuration (Red Hat/CentOS/Fedora)                         |
| `grub2-install /dev/sda`                     | Install GRUB on Red Hat-based systems (RHEL/CentOS/Fedora)                  |
| `nano /etc/default/grub`                     | Edit GRUB configuration file for setting timeout, default OS, etc.          |

#### GRUB Configuration Example

You can manually edit `/etc/default/grub` to modify boot options, such as default kernel, timeout, or adding kernel boot parameters.

```bash
GRUB_DEFAULT=0
GRUB_TIMEOUT=5
GRUB_CMDLINE_LINUX="quiet splash"
GRUB_GFXMODE=1920x1080
```
After making changes, update the GRUB configuration:
```bash
sudo update-grub
```

### EFI/UEFI Firmware Management

EFI (Extensible Firmware Interface) or UEFI (Unified Extensible Firmware Interface) is the modern replacement for the traditional BIOS. It manages the system boot process and offers advanced features like secure boot, boot entries management, and boot order control.

#### EFI/UEFI Commands

| Command                                      | Description                                                                 |
|----------------------------------------------|-----------------------------------------------------------------------------|
| `efibootmgr`                                 | Manage UEFI boot entries and settings                                       |
| `efibootmgr -v`                              | List all UEFI boot entries in verbose mode                                  |
| `efibootmgr -n <boot-number>`                | Set the next boot entry for the system to boot from once                    |
| `efibootmgr -o 0001,0002`                    | Change the boot order to prioritize boot entry 0001 followed by 0002        |
| `efibootmgr -b 0003 -B`                      | Remove the UEFI boot entry number 0003                                      |
| `efibootmgr -c -d /dev/sda -p 1 -L "Linux" -l /vmlinuz` | Create a new boot entry for Linux on the EFI partition on `/dev/sda1`     |
| `efibootmgr -t 5`                            | Set a 5-second timeout for the UEFI boot menu                               |
| `efibootmgr -a <boot-number>`                | Activate a specific boot entry                                              |

---

#### Viewing and Modifying EFI Variables

EFI variables contain information about system settings and configuration.

| Command                                      | Description                                                                 |
|----------------------------------------------|-----------------------------------------------------------------------------|
| `ls /sys/firmware/efi/efivars/`              | List all EFI variables on the system                                        |
| `cat /sys/firmware/efi/fw_platform_size`     | Display whether the platform is 32-bit or 64-bit UEFI                       |
| `efivar --list`                              | List all UEFI variables in a readable format                                |
| `efivar --print <variable>`                  | Display detailed information about a specific EFI variable                  |
| `modprobe efivars`                           | Load the `efivars` module to access UEFI variables                         |

---

#### Secure Boot Management

Secure Boot is a feature of UEFI that only allows signed software (such as bootloaders and operating systems) to boot. 

| Command                                      | Description                                                                 |
|----------------------------------------------|-----------------------------------------------------------------------------|
| `mokutil --sb-state`                         | Check the current state of Secure Boot                                      |
| `mokutil --enable-validation`                | Enable Secure Boot validation                                               |
| `mokutil --disable-validation`               | Disable Secure Boot validation                                              |
| `mokutil --list-enrolled`                    | List the keys enrolled in Secure Boot                                       |
| `mokutil --import <keyfile>`                 | Import a new key to be used for Secure Boot                                 |
| `mokutil --reset`                            | Reset all Secure Boot keys to their default state                           |

---

#### Booting into UEFI Firmware

To enter the UEFI firmware settings from Linux:

1. **Systemd-based distributions**:
   ```bash
   systemctl reboot --firmware-setup

', 'cyan', 0, 'Published'),
            ('4f2e9f27-9374-53b6-87f4-5cc2724fc754', 1, now(), now(), 'git', 'Git Commands Cheat Sheet', 'Git', 'Everyday and advanced Git commands for commits, branches, remotes, worktrees, recovery, configuration, and maintenance.', 'https://github.com/Nikoo-Asadnejad/Git_Comands_Cheat_Sheet', '240a4a791556420f6a773cfd79e2cb93cf7232f8', '# Git Commands Cheat Sheet

This cheat sheet provides a quick reference to commonly used Git commands, from beginner to advanced.

---

# Basic Commands

| Command | Description |
|---------|-------------|
| `git init` | Initialize a new Git repository. |
| `git clone <repo>` | Clone a repository. |
| `git status` | Show working tree status. |
| `git add <file>` | Stage a file. |
| `git add .` | Stage all changes. |
| `git add -p` | Interactively stage parts of files. |
| `git commit -m "message"` | Commit staged changes. |
| `git commit -a -m "message"` | Stage tracked files and commit. |
| `git commit --amend` | Modify the previous commit. |
| `git commit --amend --no-edit` | Add staged changes to the previous commit without changing its message. |
| `git log` | View commit history. |
| `git log --oneline` | Compact commit history. |
| `git log --graph --all --decorate` | Visualize the complete commit graph. |
| `git diff` | Show unstaged changes. |
| `git diff --cached` | Show staged changes. |
| `git diff HEAD` | Show all changes since last commit. |
| `git diff <commit1> <commit2>` | Compare two commits. |
| `git shortlog -sn` | Show commit counts per contributor. |

---

# Branching

| Command | Description |
|---------|-------------|
| `git branch` | List branches. |
| `git branch -a` | List local and remote branches. |
| `git branch <branch>` | Create a branch. |
| `git checkout <branch>` | Switch branches. |
| `git checkout -b <branch>` | Create and switch to a branch. |
| `git switch <branch>` | Switch branches (modern alternative). |
| `git switch -c <branch>` | Create and switch to a new branch. |
| `git merge <branch>` | Merge a branch. |
| `git merge --no-ff <branch>` | Force a merge commit. |
| `git rebase <branch>` | Rebase onto another branch. |
| `git rebase -i HEAD~5` | Interactive rebase of the last 5 commits. |
| `git cherry-pick <commit>` | Apply a specific commit. |
| `git branch -d <branch>` | Delete a merged branch. |
| `git branch -D <branch>` | Force delete a branch. |
| `git branch -m <new-name>` | Rename current branch. |

---

# Remote Repositories

| Command | Description |
|---------|-------------|
| `git remote -v` | Show remotes. |
| `git remote add <name> <url>` | Add a remote. |
| `git remote remove <name>` | Remove a remote. |
| `git remote rename <old> <new>` | Rename a remote. |
| `git remote show <remote>` | Show remote details. |
| `git fetch` | Fetch all remotes. |
| `git fetch --all --prune` | Fetch all remotes and remove deleted remote branches. |
| `git pull` | Fetch and merge. |
| `git pull --rebase` | Fetch and rebase instead of merge. |
| `git push` | Push current branch. |
| `git push -u origin <branch>` | Push and set upstream branch. |
| `git push --force-with-lease` | Safer force push. |
| `git push origin --delete <branch>` | Delete remote branch. |

---

# Git Worktrees

Git Worktrees allow you to work on multiple branches simultaneously without creating multiple clones.

| Command | Description |
|---------|-------------|
| `git worktree list` | List all worktrees. |
| `git worktree add ../feature feature-branch` | Create a worktree for an existing branch. |
| `git worktree add -b feature ../feature` | Create a new branch and worktree. |
| `git worktree remove ../feature` | Remove a worktree. |
| `git worktree prune` | Remove stale worktree metadata. |
| `git worktree lock` | Prevent a worktree from being pruned. |
| `git worktree unlock` | Unlock a worktree. |
| `git worktree repair` | Repair broken worktree metadata. |

### Example

```bash
git checkout main

git worktree add ../feature-login feature/login

cd ../feature-login

# main and feature/login are now open simultaneously
```

### Benefits

- Work on multiple branches simultaneously.
- No need to stash changes when switching tasks.
- Faster than cloning repositories.
- Great for code reviews and hotfixes.

---

# Stashing Changes

| Command | Description |
|---------|-------------|
| `git stash` | Stash current changes. |
| `git stash push -m "message"` | Stash with a message. |
| `git stash -u` | Include untracked files. |
| `git stash list` | List stashes. |
| `git stash show` | Show stash summary. |
| `git stash show -p` | Show full stash diff. |
| `git stash apply` | Apply a stash. |
| `git stash pop` | Apply and remove latest stash. |
| `git stash drop` | Delete a stash. |
| `git stash clear` | Delete all stashes. |

---

# Viewing Changes

| Command | Description |
|---------|-------------|
| `git show <commit>` | Show commit details. |
| `git show HEAD` | Show latest commit. |
| `git blame <file>` | Show line authorship. |
| `git log --stat` | Show commit statistics. |
| `git log --name-only` | Show modified files. |
| `git log --follow <file>` | Track file history across renames. |
| `git diff --word-diff` | Show word-level changes. |
| `git whatchanged` | Show changed files for each commit. |

---

# Undoing Changes

| Command | Description |
|---------|-------------|
| `git restore <file>` | Restore a file. |
| `git restore --staged <file>` | Unstage a file. |
| `git checkout -- <file>` | Discard changes (legacy). |
| `git reset <file>` | Unstage a file. |
| `git reset --soft HEAD~1` | Undo last commit and keep changes staged. |
| `git reset HEAD~1` | Undo last commit and keep changes unstaged. |
| `git reset --hard HEAD` | Reset everything to the latest commit. |
| `git revert <commit>` | Undo a commit with a new commit. |
| `git clean -fd` | Remove untracked files and directories. |
| `git clean -fdx` | Remove ignored files as well. |

---

# Tags

| Command | Description |
|---------|-------------|
| `git tag` | List tags. |
| `git tag <tag>` | Create a lightweight tag. |
| `git tag -a <tag> -m "message"` | Create an annotated tag. |
| `git show <tag>` | Show tag details. |
| `git push origin <tag>` | Push a tag. |
| `git push --tags` | Push all tags. |
| `git tag -d <tag>` | Delete a local tag. |
| `git push origin --delete <tag>` | Delete a remote tag. |

---

# Advanced Commands

| Command | Description |
|---------|-------------|
| `git reflog` | View all HEAD movements (excellent for recovering lost commits). |
| `git bisect start` | Start binary search for a bug. |
| `git bisect good` | Mark a commit as good. |
| `git bisect bad` | Mark a commit as bad. |
| `git bisect reset` | Finish bisect session. |
| `git cherry -v` | Show commits not yet merged upstream. |
| `git describe --tags` | Show the nearest tag to the current commit. |
| `git archive` | Create a ZIP/TAR archive of the repository. |
| `git fsck` | Verify repository integrity. |
| `git gc` | Optimize and clean the repository. |
| `git maintenance run` | Run Git maintenance tasks. |
| `git sparse-checkout init` | Enable sparse checkout. |
| `git sparse-checkout set <dir>` | Check out only selected directories. |
| `git submodule update --init --recursive` | Initialize and update submodules. |
| `git submodule foreach git pull` | Pull updates in all submodules. |

---

# Configuration

| Command | Description |
|---------|-------------|
| `git config --global user.name "Name"` | Set your username. |
| `git config --global user.email "email@example.com"` | Set your email. |
| `git config --list` | Display current configuration. |
| `git config --global alias.st status` | Create a Git alias. |
| `git config --global core.editor "code --wait"` | Set default editor. |
| `git config --global init.defaultBranch main` | Set default branch name. |

---

# Helpful Aliases

| Alias | Expands To |
|------|-------------|
| `git st` | `git status` |
| `git co` | `git checkout` |
| `git sw` | `git switch` |
| `git br` | `git branch` |
| `git ci` | `git commit` |
| `git lg` | `git log --graph --decorate --oneline --all` |
| `git last` | `git log -1 HEAD` |

### Configure aliases

```bash
git config --global alias.st status
git config --global alias.co checkout
git config --global alias.sw switch
git config --global alias.br branch
git config --global alias.ci commit
git config --global alias.last "log -1 HEAD"
git config --global alias.lg "log --graph --decorate --oneline --all"
```

---

# Help

| Command | Description |
|---------|-------------|
| `git help` | Show Git help. |
| `git <command> --help` | Show help for a specific command. |
| `git config --help` | Configuration documentation. |

---

# Professional Tips

- Use `git pull --rebase` to maintain a cleaner commit history.
- Use `git push --force-with-lease` instead of `--force`.
- Learn `git reflog`—it''s one of Git''s most valuable recovery tools.
- Use Git Worktrees to work on multiple branches simultaneously.
- Clean up your commit history with `git rebase -i` before opening a pull request.
- Use `git bisect` to quickly identify the commit that introduced a bug.
- Consider sparse checkout when working in very large monorepositories.
', 'magenta', 1, 'Published'),
            ('8d865410-b156-5614-8348-c49a90847109', 1, now(), now(), 'kubernetes', 'Kubernetes Commands Cheat Sheet', 'Kubernetes', 'Quick kubectl and Helm references for pods, deployments, services, configuration, storage, debugging, networking, and RBAC.', 'https://github.com/Nikoo-Asadnejad/Kubernetes-Cheat-Sheet', 'ea5e3f5d54b5210836bf65cb3ff0966400298fcd', '# Kubernetes Commands Cheat Sheet

A comprehensive Kubernetes (k8s) cheat sheet covering common commands, concepts, and configurations.

## Table of Contents
- [Basic Commands](#basic-commands)
- [Pods](#pods)
- [Deployments](#deployments)
- [Services](#services)
- [ConfigMaps & Secrets](#configmaps--secrets)
- [Namespaces](#namespaces)
- [Volumes & Persistent Volumes](#volumes--persistent-volumes)
- [Logging & Debugging](#logging--debugging)
- [Helm](#helm)
- [Networking](#networking)
- [RBAC (Role-Based Access Control)](#rbac-role-based-access-control)
- [Miscellaneous](#miscellaneous)

---

## Basic Commands
| Command | Description |
|---------|-------------|
| `kubectl version --client` | Check Kubernetes version |
| `kubectl cluster-info` | Get cluster information |
| `kubectl get nodes` | List all nodes |
| `kubectl describe node <node-name>` | Get detailed node information |
| `kubectl get componentstatuses` | View system component statuses |

## Pods
| Command | Description |
|---------|-------------|
| `kubectl get pods` | List all pods |
| `kubectl describe pod <pod-name>` | Get pod details |
| `kubectl apply -f pod.yaml` | Create a pod from YAML |
| `kubectl delete pod <pod-name>` | Delete a pod |
| `kubectl exec -it <pod-name> -- /bin/sh` | Execute a command inside a pod |

## Deployments
| Command | Description |
|---------|-------------|
| `kubectl get deployments` | List all deployments |
| `kubectl describe deployment <deployment-name>` | Describe a deployment |
| `kubectl scale deployment <deployment-name> --replicas=3` | Scale a deployment |
| `kubectl rollout undo deployment <deployment-name>` | Rollback a deployment |

## Services
| Command | Description |
|---------|-------------|
| `kubectl get services` | List all services |
| `kubectl describe service <service-name>` | Describe a service |
| `kubectl expose deployment <deployment-name> --type=LoadBalancer --port=80` | Expose a deployment as a service |

## ConfigMaps & Secrets
| Command | Description |
|---------|-------------|
| `kubectl create configmap <name> --from-literal=key=value` | Create a ConfigMap |
| `kubectl get configmaps` | List all ConfigMaps |
| `kubectl create secret generic <name> --from-literal=password=secret` | Create a Secret |
| `kubectl get secrets` | List all Secrets |

## Namespaces
| Command | Description |
|---------|-------------|
| `kubectl get namespaces` | List all namespaces |
| `kubectl create namespace <namespace-name>` | Create a new namespace |
| `kubectl delete namespace <namespace-name>` | Delete a namespace |

## Volumes & Persistent Volumes
| Command | Description |
|---------|-------------|
| `kubectl get pv` | List persistent volumes |
| `kubectl get pvc` | List persistent volume claims |
| `kubectl describe pv <pv-name>` | Describe a persistent volume |

## Logging & Debugging
| Command | Description |
|---------|-------------|
| `kubectl logs <pod-name>` | View logs of a pod |
| `kubectl logs <pod-name> -c <container-name>` | View logs of a container within a pod |
| `kubectl describe pod <pod-name>` | Debug a failing pod |

## Helm
| Command | Description |
|---------|-------------|
| `helm install <release-name> <chart-name>` | Install Helm chart |
| `helm list` | List installed Helm releases |
| `helm uninstall <release-name>` | Uninstall a Helm release |

## Networking
| Command | Description |
|---------|-------------|
| `kubectl get services` | List all services |
| `kubectl get ingress` | List all ingress resources |
| `kubectl describe ingress <ingress-name>` | Describe an ingress resource |
| `kubectl get networkpolicy` | List all network policies |

## RBAC (Role-Based Access Control)
| Command | Description |
|---------|-------------|
| `kubectl get roles` | List all roles |
| `kubectl get rolebindings` | List all role bindings |
| `kubectl get clusterroles` | List all cluster roles |
| `kubectl get clusterrolebindings` | List all cluster role bindings |
| `kubectl describe role <role-name>` | Describe a specific role |

## Miscellaneous
| Command | Description |
|---------|-------------|
| `kubectl apply -f <file.yaml>` | Apply configuration from a YAML file |
| `kubectl delete -f <file.yaml>` | Delete resources using a YAML file |
| `kubectl api-resources` | Get API resources |

---

', 'blue', 2, 'Published'),
            ('88e05fa0-c1bd-51b5-bc9d-81b9f1b67d06', 1, now(), now(), 'docker', 'Docker Commands Cheat Sheet', 'Docker', 'Practical Docker commands for images, containers, networks, volumes, Compose, Buildx, registries, monitoring, and Swarm.', 'https://github.com/Nikoo-Asadnejad/Docker-Commands-Cheat-Sheet', '90d2e4dddba24e70f555c3c095c1e43e1ee93142', '# Docker Command Cheat Sheet

This cheat sheet provides a quick reference for common Docker commands.

## Table of Contents

- [Getting Started](#getting-started)
- [Images](#images)
- [Containers](#containers)
- [Networking](#networking)
- [Volumes](#volumes)
- [Inspection & Formatting](#inspection--formatting)
- [Resource Monitoring](#resource-monitoring)
- [Security](#security)
- [Context & Remote Hosts](#context--remote-hosts)
- [Buildx & Multi-Platform](#buildx--multi-platform)
- [Registry & Login](#registry--login)
- [Docker Compose](#docker-compose)
- [Docker Swarm](#docker-swarm)

## Getting Started

| Command                                      | Description                                         |
|----------------------------------------------|-----------------------------------------------------|
| `docker --version`                           | Display the installed Docker version                |
| `docker info`                                | Display system-wide information about Docker        |
| `docker help`                                | Display help for Docker commands                    |

---

## Images

| Command                                      | Description                                         |
|----------------------------------------------|-----------------------------------------------------|
| `docker pull <image>`                        | Pull an image from Docker Hub                       |
| `docker images`                              | List all available images                           |
| `docker rmi <image>`                         | Remove an image                                     |
| `docker build -t <image-name>:<tag> <path>`| Build an image from a Dockerfile                    |
| `docker tag <source-image> <target-image>`  | Tag an image with a new name                       |
| `docker search <term>`                       | Search for images on Docker Hub                     |
| `docker history <image>` | Show image layer history |
| `docker save -o file.tar <image>` | Save image to tar archive |
| `docker load -i file.tar` | Load image from tar archive |
| `docker image inspect <image>` | Detailed image info |
| `docker image prune -a` | Remove unused images |
---

## Containers

| Command                                      | Description                                         |
|----------------------------------------------|-----------------------------------------------------|
| `docker run <image>`                         | Run a command in a new container                    |
| `docker run -d <image>`                      | Run a container in detached mode                    |
| `docker run -d  --name <name> -p <Serverport>:<containerport> <image>`                      | Run a container in detached mode give it specific name and map the port of the container                   |
| `docker run -tid --name <name> --memory 60mb -p 5050:80`                 | Run a container and specify memory for it    |
| `docker run -tid <image> sh`                 | Open shell of the container in current terminal     |
| `docker ps` or `docker container ls`         | List running containers                             |
| `docker ps -a` or `docker container ls -a`   | List all containers, including stopped ones         |
| `docker stop <container>`                    | Stop a running container                            |
| `docker stop -60 <container>`                | Stop a running container in 60 sec                  |
| `docker container kill <container>`          | Kill a running container                            |
| `docker start <container>`                   | Start a stopped container                           |
| `docker restart <container>`                 | Restart a container                                 |
| `docker rm <container>`                      | Remove a stopped container                          |
| `docker rm <container> --force`              | Remove a stopped container forcably                 |
| `docker exec -it <container> <command>`      | Execute a command inside a running container        |
| `docker logs <container>`                    | Fetch the logs of a container                       |
| `docker attach <container>` | Attach terminal to running container |
| `docker pause <container>` | Pause all processes |
| `docker unpause <container>` | Resume paused container |
| `docker rename <old> <new>` | Rename container |
| `docker update --memory 200m <container>` | Update container resources |
| `docker wait <container>` | Wait until container stops |
---

## Networking


| Command                                      | Description                                         |
|----------------------------------------------|-----------------------------------------------------|
| `docker network ls`                          | List all existing Docker networks. Displays details such as network name, ID, driver type, and scope. |
| `docker network create <network-name>`      | Create a new user-defined network with the specified name. By default, it uses the `bridge` driver. |
| `docker network create --driver <driver-name> <network-name>` | Create a network using a specific driver (e.g., `bridge`, `overlay`, `host`, or `none`). |
| `docker network rm <network-name>`          | Remove a Docker network. The network must not be in use by any containers. |
| `docker network inspect <network-name>`     | Display detailed information about a network, including connected containers, IP ranges, and driver type. |
| `docker run --network <network-name> <image>`| Start a container and connect it to a specific network at runtime. |
| `docker network connect <network-name> <container-id>` | Connect an existing container to a specified network. |
| `docker network disconnect <network-name> <container-id>` | Disconnect a container from a specific network. |
| `docker network prune`                      | Remove all unused Docker networks. Be cautious as it deletes networks not being used by containers. |
| `docker-compose up`                         | Automatically creates and manages a network for the services defined in the `docker-compose.yml` file. |
| `docker network create --subnet=<CIDR> <network-name>` | Create a network with a custom subnet (CIDR notation). |
| `docker network create --gateway=<IP> <network-name>` | Create a network with a custom gateway IP address. |
| `docker network create -o com.docker.network.bridge.name=<bridge-name> <network-name>` | Create a `bridge` network with a specific bridge name. |

## Inspection & Formatting

| Command | Description |
|--------|-------------|
| `docker inspect <object>` | Low-level details (JSON) |
| `docker inspect -f ''{{.State.Status}}'' <container>` | Format output |
| `docker ps --format "table {{.Names}}\t{{.Status}}"` | Custom table output |

---

## Volumes

| Command                                      | Description                                         |
|----------------------------------------------|-----------------------------------------------------|
| `docker volume ls`                           | List all volumes                                    |
| `docker volume create <volume-name>`        | Create a new volume                                 |
| `docker volume rm <volume-name>`            | Remove a volume                                     |
| `docker run -v <volume-name>:<container-path> <image>`| Mount a volume into a container             |
| `docker volume create --driver local --opt type=nfs  --opt o=addr=<NFS_SERVER_IP>,rw --opt device=:/export/shared  my-nfs-volume` | Create centrlized nfs sharing volume |

---

## Resource Monitoring

| Command | Description |
|--------|-------------|
| `docker stats` | Live resource usage of containers |
| `docker top <container>` | Running processes in container |
| `docker events` | Real-time Docker events |

---

## Security

| Command | Description |
|--------|-------------|
| `docker scan <image>` | Scan image for vulnerabilities |
| `docker trust inspect <image>` | Verify image signatures |

---

## Registry & Login

| Command | Description |
|--------|-------------|
| `docker login` | Login to registry |
| `docker logout` | Logout |
| `docker push <image>` | Push image to registry |
| `docker pull <image>` | Pull image |

---

## Context & Remote Hosts

| Command | Description |
|--------|-------------|
| `docker context ls` | List contexts |
| `docker context create <name>` | Create new context |
| `docker context use <name>` | Switch context |

---

## Buildx & Multi-Platform

| Command | Description |
|--------|-------------|
| `docker buildx ls` | List builders |
| `docker buildx create` | Create builder |
| `docker buildx build --platform linux/amd64,linux/arm64 .` | Multi-arch build |
| `docker buildx bake` | Build from config |

---

## Docker Compose

| Command                                      | Description                                         |
|----------------------------------------------|-----------------------------------------------------|
| `docker-compose up`                          | Start all services defined in a `docker-compose.yml` file. Creates and starts containers as needed. |
| `docker-compose up -d`                       | Start services in detached mode (running in the background). |
| `docker-compose down`                        | Stop and remove containers, networks, volumes, and images created by `docker-compose up`. |
| `docker-compose down -v`                     | Stop and remove services along with their associated volumes. |
| `docker-compose ps`                          | List the status of containers for the services defined in the `docker-compose.yml` file. |
| `docker-compose logs`                        | View logs for all running services. By default, it displays real-time logs. |
| `docker-compose logs -f`                     | Follow logs in real-time for services defined in the `docker-compose.yml` file. |
| `docker-compose build`                       | Build or rebuild images for services defined in the `docker-compose.yml` file. |
| `docker-compose build --no-cache`            | Build services without using the cache. Forces a fresh build. |
| `docker-compose pull`                        | Pull the latest images for all services defined in the `docker-compose.yml` file. |
| `docker-compose start`                       | Start containers for services that were stopped but not removed. |
| `docker-compose stop`                        | Stop running containers without removing them. They can be restarted later using `docker-compose start`. |
| `docker-compose restart`                     | Restart running containers for services defined in the `docker-compose.yml` file. |
| `docker-compose exec <service-name> <command>` | Execute a command inside a running service container. |
| `docker-compose run <service-name> <command>` | Run a one-off command in a new container for a service. |
| `docker-compose config`                      | Validate and view the configuration of the `docker-compose.yml` file. |
| `docker-compose config --services`           | List all services defined in the `docker-compose.yml` file. |
| `docker-compose config --volumes`            | List all volumes defined in the `docker-compose.yml` file. |
| `docker-compose kill`                        | Forcefully stop running containers for all services. |
| `docker-compose rm`                          | Remove stopped service containers. Prompts for confirmation by default. |
| `docker-compose rm -f`                       | Remove stopped service containers without confirmation. |
| `docker-compose version`                     | Display the installed version of Docker Compose. |

---

## Docker Swarm

| Command                                      | Description                                         |
|----------------------------------------------|-----------------------------------------------------|
| `docker swarm init`                          | Initialize a new Swarm and make the current node the Swarm manager. |
| `docker swarm join --token <token> <manager-ip>:<port>` | Join a Swarm as a worker node using the provided token and manager IP. |
| `docker swarm join-token manager`           | Display the join token command to add another manager node. |
| `docker swarm join-token worker`            | Display the join token command to add a worker node. |
| `docker swarm leave`                        | Leave the Swarm. Use `--force` if the node is a manager. |
| `docker service create --name <service-name> <image>` | Create a new service in the Swarm using the specified image. |
| `docker service update <service-name> --image <new-image>` | Update an existing service to use a new image. |
| `docker service ls`                          | List all services running in the Swarm. |
| `docker service ps <service-name>`           | List all tasks (containers) of a specific service. |
| `docker service logs <service-name>`         | View logs for a specific service. |
| `docker service rm <service-name>`           | Remove a service from the Swarm. |
| `docker service scale <service-name>=<replica-count>` | Scale a service to the specified number of replicas. |
| `docker node ls`                             | List all nodes in the Swarm, showing their roles, availability, and status. |
| `docker node ps <node-id>`                   | List tasks running on a specific node. |
| `docker node rm <node-id>`                   | Remove a node from the Swarm. The node must leave the Swarm first. |
| `docker node update --availability <active|pause|drain> <node-id>` | Change the availability state of a node. |
| `docker stack deploy -c <compose-file.yml> <stack-name>` | Deploy a stack using a Docker Compose file. |
| `docker stack ls`                            | List all deployed stacks in the Swarm. |
| `docker stack ps <stack-name>`               | List all tasks in a stack. |
| `docker stack rm <stack-name>`               | Remove a deployed stack. |
| `docker inspect <object>`                    | Inspect the details of any Docker object (node, service, task, etc.). |
| `docker events`                              | Display real-time events from the Swarm. |
| `docker swarm update --task-history-limit <value>` | Update Swarm settings, such as task history limit. |
', 'green', 3, 'Published');
        INSERT INTO cheat_sheet_skills (owner_id, skill_id, position, featured_position)
        SELECT v.owner_id, v.skill_id, v.position, v.featured_position
        FROM (VALUES
            ('1eeb14df-9339-5d71-8d2e-abdb0319b3f4'::uuid, '15f6d64d-d4b7-591a-b825-d5b961e83139'::uuid, 0, NULL::integer),
            ('4f2e9f27-9374-53b6-87f4-5cc2724fc754'::uuid, '4ada94af-a4b5-5130-8e45-a996842f2871'::uuid, 0, NULL::integer),
            ('8d865410-b156-5614-8348-c49a90847109'::uuid, '0aa74fe8-d22d-5585-a35e-898ebdc65b21'::uuid, 0, NULL::integer),
            ('88e05fa0-c1bd-51b5-bc9d-81b9f1b67d06'::uuid, 'cda0683e-a258-5812-8dc4-35a73feebbae'::uuid, 0, NULL::integer)
        ) AS v(owner_id, skill_id, position, featured_position)
        JOIN skills t ON t.id = v.skill_id;
        changed := true;
    END IF;

    IF NOT EXISTS (SELECT 1 FROM profiles) THEN
        INSERT INTO profiles (id, version, created_at, updated_at, name, localized_name, title, summary, location, image) VALUES
            ('f0ef3e14-5e79-5507-9338-31eebb7b0d94', 1, now(), now(), 'Nikoo Asadnejad', 'نیکو اسدنژاد', 'Senior Software Engineer', 'I am a Senior Software Engineer, backend developer, and software consultant designing reliable, high-performance software with C#, .NET, distributed systems, and modern architecture practices. I am also familiar with Agentic AI, RAG, LangChain, and LangGraph.', 'Tehran, Iran', '{"URL":"/assets/nikoo-asadnejad-profile.webp","AltText":"Nikoo Asadnejad"}'::jsonb);
        INSERT INTO profile_highlight_skills (owner_id, skill_id, position, featured_position)
        SELECT v.owner_id, v.skill_id, v.position, v.featured_position
        FROM (VALUES
            ('f0ef3e14-5e79-5507-9338-31eebb7b0d94'::uuid, 'ad111e4c-295a-5035-b687-ee89c57fa3c2'::uuid, 0, NULL::integer),
            ('f0ef3e14-5e79-5507-9338-31eebb7b0d94'::uuid, '57363a09-0ccf-553d-bd0d-c2a24b0c0c37'::uuid, 1, NULL::integer),
            ('f0ef3e14-5e79-5507-9338-31eebb7b0d94'::uuid, '281adffc-7f40-5733-b50d-5be5103f8578'::uuid, 2, NULL::integer),
            ('f0ef3e14-5e79-5507-9338-31eebb7b0d94'::uuid, '3119e8ff-a435-5d1d-92aa-4ac5ccab4319'::uuid, 3, NULL::integer),
            ('f0ef3e14-5e79-5507-9338-31eebb7b0d94'::uuid, 'b6636336-0b6b-5ca5-b779-07e3bac39023'::uuid, 4, NULL::integer),
            ('f0ef3e14-5e79-5507-9338-31eebb7b0d94'::uuid, '2dbdc059-ce28-5543-896f-dd51d88ec1a0'::uuid, 5, NULL::integer),
            ('f0ef3e14-5e79-5507-9338-31eebb7b0d94'::uuid, '99ebe6ff-1e73-58d6-a652-229b9cb33fd7'::uuid, 6, NULL::integer),
            ('f0ef3e14-5e79-5507-9338-31eebb7b0d94'::uuid, 'b1643352-d920-59ad-b85f-dc8e26196874'::uuid, 7, NULL::integer),
            ('f0ef3e14-5e79-5507-9338-31eebb7b0d94'::uuid, 'cda0683e-a258-5812-8dc4-35a73feebbae'::uuid, 8, NULL::integer),
            ('f0ef3e14-5e79-5507-9338-31eebb7b0d94'::uuid, '0aa74fe8-d22d-5585-a35e-898ebdc65b21'::uuid, 9, NULL::integer),
            ('f0ef3e14-5e79-5507-9338-31eebb7b0d94'::uuid, 'cceb32ed-f73f-5771-9701-18160bf14744'::uuid, 10, NULL::integer),
            ('f0ef3e14-5e79-5507-9338-31eebb7b0d94'::uuid, 'ab1657f0-ad99-54ff-8206-3a341a3ec655'::uuid, 11, NULL::integer),
            ('f0ef3e14-5e79-5507-9338-31eebb7b0d94'::uuid, '4ada94af-a4b5-5130-8e45-a996842f2871'::uuid, 12, NULL::integer),
            ('f0ef3e14-5e79-5507-9338-31eebb7b0d94'::uuid, '96f94f75-7448-5435-b62a-d28b2da8cbc5'::uuid, 13, NULL::integer),
            ('f0ef3e14-5e79-5507-9338-31eebb7b0d94'::uuid, '15f6d64d-d4b7-591a-b825-d5b961e83139'::uuid, 14, NULL::integer),
            ('f0ef3e14-5e79-5507-9338-31eebb7b0d94'::uuid, 'a7c8381b-6050-571e-b1f7-f4ce2644075e'::uuid, 15, NULL::integer),
            ('f0ef3e14-5e79-5507-9338-31eebb7b0d94'::uuid, '2501323a-9cfb-52fa-b922-b0327749c364'::uuid, 16, NULL::integer)
        ) AS v(owner_id, skill_id, position, featured_position)
        JOIN skills t ON t.id = v.skill_id;
        INSERT INTO profile_links (owner_id, target_id, position)
        SELECT v.owner_id, v.target_id, v.position
        FROM (VALUES
            ('f0ef3e14-5e79-5507-9338-31eebb7b0d94'::uuid, '09cb95da-e423-5531-80d6-b116fcfc1e3d'::uuid, 0),
            ('f0ef3e14-5e79-5507-9338-31eebb7b0d94'::uuid, '934565cc-e54d-52d9-907d-b24c9b4a468a'::uuid, 1),
            ('f0ef3e14-5e79-5507-9338-31eebb7b0d94'::uuid, '8b6cebb7-c34f-5661-9474-d63693dd3d11'::uuid, 2),
            ('f0ef3e14-5e79-5507-9338-31eebb7b0d94'::uuid, 'e966bdb9-509c-5d90-9489-cdad229c1db0'::uuid, 3)
        ) AS v(owner_id, target_id, position)
        JOIN links t ON t.id = v.target_id;
        changed := true;
    END IF;

    IF NOT EXISTS (SELECT 1 FROM resumes) THEN
        INSERT INTO resumes (id, version, created_at, updated_at, summary, cv_document_url, cv_preview_url) VALUES
            ('027f762a-5da9-5966-b89b-e9d094f3b5c4', 1, now(), now(), '["Senior Software Engineer with 5+ years of experience building scalable **C#/.NET** applications and distributed systems. Experienced in **system design**, **software architecture**, **microservices**, **event-driven architecture**, **DDD**, and **CQRS**, with practical expertise in observability using **OpenTelemetry**, **ELK**, and **Grafana**.","I develop **AI agent skills** for incident investigation and financial discrepancy analysis, and automate software development through **autonomous coding agents**. My personal projects include **LLM agents**, **MCP tools**, and a security-focused **RAG system** leveraging **Python**, **LangChain**, **LangGraph**, **Qdrant**, hybrid retrieval with **BM25**, reranking, and evaluation.","Alongside my backend expertise, I am familiar with **Linux**, **Docker**, **Kubernetes**, and cloud-native technologies, have foundational knowledge of Go, and leverage **Claude Code**, **Cursor**, and **Codex** in development workflows. I am currently pursuing an **M.Sc. in Software Engineering**, with a strong interest in AI research."]'::jsonb, '/assets/nikoo-asadnejad-cv.pdf', '/assets/nikoo-asadnejad-cv-preview.html');
        INSERT INTO resume_experiences (id, resume_id, start_date, end_date, company_name, company_description, company_logo_url, company_url, job_title, achievements, display_order) VALUES
            ('6efeafd5-2c65-5b1e-8c59-f39a3aaebb72', '027f762a-5da9-5966-b89b-e9d094f3b5c4', '2022-10', NULL, 'Fly Today', 'One of Iran’s leading travel technology companies, with a team of up to 400 employees, connecting travelers to 900+ airlines and 2.5M hotels worldwide through a unified booking platform. Its platform recorded 300M+ website visits and 110% growth in new-user registrations in 2024–25.', '/assets/companies/flytoday.jpeg', 'https://www.flytoday.ir/', 'Senior Backend Engineer', '["Owned end-to-end train, bus and activities booking and hotel recommendation systems, from requirements and design to deployment and maintenance.","Built scalable systems with **Clean Architecture**, **DDD**, **CQRS**, **microservices**, **SOA** and modular monoliths; **gRPC**, **RabbitMQ**, **SignalR**, **YARP** and Ocelot.","Designed an event-sourced financial ledger for traceability and consistency; implemented an extensible wallet using **Chain of Responsibility**, **Strategy** and **Factory** patterns.","Improved system performance and reliability to support thousands of concurrent users through **Redis** and in-memory caching, asynchronous and parallel programming, resolving **race conditions** and **concurrency bottlenecks**, **SQL optimization**, and **MongoDB indexing**; implemented fuzzy and semantic hotel search using **Elasticsearch**.","Enhanced reliability with **OpenTelemetry**, **ELK**, **Prometheus**, tracing, metrics, health checks, retries and circuit breakers; designed **CI/CD pipelines**, Docker containers and unit/architecture tests.","Built **AI agent skills** and tools for incident and financial discrepancy analysis: Elasticsearch, OpenTelemetry and Seq logs, app-pool health, dependencies, and financial and supplier logs.","Automated development using **AI coding agents**: task retrieval, planning, clarification and assignee notifications, implementation, PR creation and Grok review resolution. Built an observer agent for health and progress reports.","Conducted **code reviews** and **mentored junior developers**."]'::jsonb, 0),
            ('ba7db973-9f47-5cf1-9345-5431212a5073', '027f762a-5da9-5966-b89b-e9d094f3b5c4', '2021-08', '2022-10', 'Kahkeshan Group of Companies | Karan', 'An enterprise technology and cybersecurity company within Kahkeshan Group, building software, hardware, and information security solutions for businesses and organizations.', '/assets/companies/kahkeshan.jpeg', 'http://www.kahkeshandana.com/', 'Backend Engineer', '["Developed features and refactored APIs in Karan’s 12 microservices (**ASP.NET Core**, **SQL Server**, **Redis**, **MongoDB**); maintained Linux-hosted crawlers and Telegram bots.","Optimized search queries (**3× faster**); built a multi-gateway payment service using the Factory pattern and a JobAlert matching service with RabbitMQ and Quartz."]'::jsonb, 1),
            ('78c9db7d-650a-5978-b987-47bece149018', '027f762a-5da9-5966-b89b-e9d094f3b5c4', '2018-09', '2022-10', 'Kahkeshan Group of Companies | Karan', '', '/assets/companies/kahkeshan.jpeg', 'http://www.kahkeshandana.com/', 'Software Support and QA Specialist', '[]'::jsonb, 2);
        INSERT INTO resume_education (id, resume_id, start_date, end_date, institution_name, field_of_study, degree_level, display_order) VALUES
            ('a04dde5b-4ae0-5141-bb13-52a3c2241364', '027f762a-5da9-5966-b89b-e9d094f3b5c4', '2024', NULL, 'Azad University, Science and Research Branch', 'Software Engineering', 'Master', 0),
            ('55e6cc2d-e293-5a6a-8044-c589211bdd8b', '027f762a-5da9-5966-b89b-e9d094f3b5c4', '2018', '2022', 'Azad University, Tehran North Branch', 'Software Engineering', 'Bachelor', 1);
        INSERT INTO resume_courses (id, resume_id, title, provider_name, duration_hours, issued_on, topics, credential_kind, certificate_image_url, certificate_document_url, credential_url, display_order) VALUES
            ('a5821f70-5e1f-557b-a11a-b5c88961a0f5', '027f762a-5da9-5966-b89b-e9d094f3b5c4', 'Docker and Kubernetes', 'CanDo', 60, '2025-02', 'Docker, Docker Swarm, Kubernetes', '', '/assets/certificates/docker-kubernetes-preview.jpg', '/assets/certificates/docker-kubernetes.pdf', '', 0),
            ('923e74eb-30c5-513f-9cb7-39242b2253fe', '027f762a-5da9-5966-b89b-e9d094f3b5c4', 'LPIC-2', 'Arjang', 50, '2024-07', 'Linux kernel, systemd, NGINX', '', '/assets/certificates/lpic-2.jpeg', '/assets/certificates/lpic-2.jpeg', '', 1),
            ('1c87aaba-c78b-5abb-addc-b73333b54677', '027f762a-5da9-5966-b89b-e9d094f3b5c4', 'LPIC-1', 'CanDo', 45, '2024-04', 'Linux commands, Bash scripts', '', '/assets/certificates/lpic-1-preview.jpg', '/assets/certificates/lpic-1.pdf', '', 2),
            ('ce7512c2-890c-5459-836e-636856ddc2d8', '027f762a-5da9-5966-b89b-e9d094f3b5c4', 'ASP.NET Core', 'Kahkeshan Noor', 140, '2021-11', '.NET Core, REST APIs', '', '/assets/certificates/asp-net-core-preview.jpg', '/assets/certificates/asp-net-core.pdf', '', 3),
            ('0f732790-8e6f-5aa8-9772-41d314fd51a2', '027f762a-5da9-5966-b89b-e9d094f3b5c4', 'MCSA Web Applications', 'Kahkeshan Noor', 20, '2020-08', 'C#, .NET, ASP.NET, MVC', '', '/assets/certificates/mcsa-web-applications-preview.jpg', '/assets/certificates/mcsa-web-applications.pdf', '', 4),
            ('ce127159-18e5-544e-8881-da2f39b50c3e', '027f762a-5da9-5966-b89b-e9d094f3b5c4', 'Web Design', 'Tehran Institute of Technology', 80, '2019-04', 'HTML, CSS, JavaScript, jQuery', '', '', '', '', 5);
        INSERT INTO resume_languages (id, resume_id, name, proficiency, display_order) VALUES
            ('644dd192-dfa8-5b64-ae13-74e71d5727f0', '027f762a-5da9-5966-b89b-e9d094f3b5c4', 'English', 'Professional', 0),
            ('661988c7-6a8d-5e6d-99a6-aa281c881f32', '027f762a-5da9-5966-b89b-e9d094f3b5c4', 'French (Français)', 'Basic', 1);
        INSERT INTO resume_skill_groups (id, resume_id, name, display_order) VALUES
            ('31988aec-2bc8-5f3c-b4ad-8f093409b724', '027f762a-5da9-5966-b89b-e9d094f3b5c4', 'Languages', 0),
            ('3da02b82-6f20-559d-b1cb-febbec6770b5', '027f762a-5da9-5966-b89b-e9d094f3b5c4', 'Architecture & Design', 1),
            ('017fdc0e-d7ac-5003-b009-148e6f0beecd', '027f762a-5da9-5966-b89b-e9d094f3b5c4', 'Backend & Communication', 2),
            ('062db7ea-128c-5852-92e1-1448905c44da', '027f762a-5da9-5966-b89b-e9d094f3b5c4', 'Databases & Search', 3),
            ('98c7056d-2bd7-537f-89fa-d817083f66e8', '027f762a-5da9-5966-b89b-e9d094f3b5c4', 'AI & Automation', 4),
            ('07c725c8-849f-5f61-bf62-7e49975215f0', '027f762a-5da9-5966-b89b-e9d094f3b5c4', 'Observability & Reliability', 5),
            ('9a1219b2-2179-50e8-8aea-669f9c8e6e92', '027f762a-5da9-5966-b89b-e9d094f3b5c4', 'DevOps & Testing', 6),
            ('efc47c2f-1fa7-591f-b11c-0bcf7682672f', '027f762a-5da9-5966-b89b-e9d094f3b5c4', 'Web', 7);
        INSERT INTO resume_skill_group_skills (owner_id, skill_id, position, featured_position)
        SELECT v.owner_id, v.skill_id, v.position, v.featured_position
        FROM (VALUES
            ('31988aec-2bc8-5f3c-b4ad-8f093409b724'::uuid, 'ad111e4c-295a-5035-b687-ee89c57fa3c2'::uuid, 0, NULL::integer),
            ('31988aec-2bc8-5f3c-b4ad-8f093409b724'::uuid, 'fc79d9d3-e6cb-5e25-a8bb-7bb157872038'::uuid, 1, NULL::integer),
            ('31988aec-2bc8-5f3c-b4ad-8f093409b724'::uuid, 'cceb32ed-f73f-5771-9701-18160bf14744'::uuid, 2, NULL::integer),
            ('31988aec-2bc8-5f3c-b4ad-8f093409b724'::uuid, 'ab1657f0-ad99-54ff-8206-3a341a3ec655'::uuid, 3, NULL::integer),
            ('31988aec-2bc8-5f3c-b4ad-8f093409b724'::uuid, '96f94f75-7448-5435-b62a-d28b2da8cbc5'::uuid, 4, NULL::integer),
            ('31988aec-2bc8-5f3c-b4ad-8f093409b724'::uuid, 'a911c364-a317-5be6-ae3d-b0da9f45f690'::uuid, 5, NULL::integer),
            ('3da02b82-6f20-559d-b1cb-febbec6770b5'::uuid, '9836a9a7-81d6-5a7a-86f1-cede59c00d2a'::uuid, 0, NULL::integer),
            ('3da02b82-6f20-559d-b1cb-febbec6770b5'::uuid, '54206cc4-f378-5bde-9090-449b56800aff'::uuid, 1, NULL::integer),
            ('3da02b82-6f20-559d-b1cb-febbec6770b5'::uuid, 'f1ff5903-c4e3-57b0-98cc-01f81c6c74a0'::uuid, 2, NULL::integer),
            ('3da02b82-6f20-559d-b1cb-febbec6770b5'::uuid, '01235237-050d-53f1-9507-d43b01bef183'::uuid, 3, NULL::integer),
            ('3da02b82-6f20-559d-b1cb-febbec6770b5'::uuid, 'ce7954bc-912b-5f62-856e-4c16e40db722'::uuid, 4, NULL::integer),
            ('3da02b82-6f20-559d-b1cb-febbec6770b5'::uuid, '56522fea-ee0b-541f-abbe-595dad495381'::uuid, 5, NULL::integer),
            ('3da02b82-6f20-559d-b1cb-febbec6770b5'::uuid, '5ff41fe9-6b14-5d1b-8905-4d2fa165c3b4'::uuid, 6, NULL::integer),
            ('3da02b82-6f20-559d-b1cb-febbec6770b5'::uuid, '2f6a8d23-6018-5582-adf1-be254809ddc4'::uuid, 7, NULL::integer),
            ('3da02b82-6f20-559d-b1cb-febbec6770b5'::uuid, '0798a52b-4436-528e-bf7e-08d48f7ec81b'::uuid, 8, NULL::integer),
            ('3da02b82-6f20-559d-b1cb-febbec6770b5'::uuid, '084a17c4-8d7d-588c-a4d5-ebf2fff12cad'::uuid, 9, NULL::integer),
            ('3da02b82-6f20-559d-b1cb-febbec6770b5'::uuid, '7d5421d7-121a-5458-8ebc-add00892be18'::uuid, 10, NULL::integer),
            ('3da02b82-6f20-559d-b1cb-febbec6770b5'::uuid, '309758a2-34b5-5363-b1ca-12fdd22ea42e'::uuid, 11, NULL::integer),
            ('3da02b82-6f20-559d-b1cb-febbec6770b5'::uuid, '0ce1efff-0026-5c78-9d52-2420217d9314'::uuid, 12, NULL::integer),
            ('3da02b82-6f20-559d-b1cb-febbec6770b5'::uuid, '65a817a5-b9b4-539d-9c57-ce33728d594b'::uuid, 13, NULL::integer),
            ('3da02b82-6f20-559d-b1cb-febbec6770b5'::uuid, '4f8d93de-6b49-5886-be8d-b0181582ee9d'::uuid, 14, NULL::integer),
            ('017fdc0e-d7ac-5003-b009-148e6f0beecd'::uuid, '57363a09-0ccf-553d-bd0d-c2a24b0c0c37'::uuid, 0, NULL::integer),
            ('017fdc0e-d7ac-5003-b009-148e6f0beecd'::uuid, '28d33583-e920-5ced-bcdc-c5fbf150dc8b'::uuid, 1, NULL::integer),
            ('017fdc0e-d7ac-5003-b009-148e6f0beecd'::uuid, '3119e8ff-a435-5d1d-92aa-4ac5ccab4319'::uuid, 2, NULL::integer),
            ('017fdc0e-d7ac-5003-b009-148e6f0beecd'::uuid, '6d0e5e32-f629-53f7-8147-1f583c3abae2'::uuid, 3, NULL::integer),
            ('017fdc0e-d7ac-5003-b009-148e6f0beecd'::uuid, '92985f09-5902-586a-a4c9-a4df04dbcbf9'::uuid, 4, NULL::integer),
            ('017fdc0e-d7ac-5003-b009-148e6f0beecd'::uuid, '01777e37-a38f-5f82-8e1d-663bdc300b09'::uuid, 5, NULL::integer),
            ('017fdc0e-d7ac-5003-b009-148e6f0beecd'::uuid, '944ceec6-71d1-54a6-a612-49573d7c81dc'::uuid, 6, NULL::integer),
            ('017fdc0e-d7ac-5003-b009-148e6f0beecd'::uuid, 'b6636336-0b6b-5ca5-b779-07e3bac39023'::uuid, 7, NULL::integer),
            ('017fdc0e-d7ac-5003-b009-148e6f0beecd'::uuid, 'd2eaeb78-58e4-571e-b38e-b7976439a46b'::uuid, 8, NULL::integer),
            ('017fdc0e-d7ac-5003-b009-148e6f0beecd'::uuid, 'b6152160-ba9e-5c97-b99a-6261f9004b26'::uuid, 9, NULL::integer),
            ('017fdc0e-d7ac-5003-b009-148e6f0beecd'::uuid, 'fbe60423-00df-56c0-a2e6-0fe29d8b000d'::uuid, 10, NULL::integer),
            ('017fdc0e-d7ac-5003-b009-148e6f0beecd'::uuid, 'f34fab25-a378-504f-a381-00d76076f4ae'::uuid, 11, NULL::integer),
            ('017fdc0e-d7ac-5003-b009-148e6f0beecd'::uuid, '6a0136e0-3135-5ffa-b3f0-24795bf015c3'::uuid, 12, NULL::integer),
            ('062db7ea-128c-5852-92e1-1448905c44da'::uuid, '281adffc-7f40-5733-b50d-5be5103f8578'::uuid, 0, NULL::integer),
            ('062db7ea-128c-5852-92e1-1448905c44da'::uuid, 'eb6f1458-bd0f-5074-aebb-a8667a8166dd'::uuid, 1, NULL::integer),
            ('062db7ea-128c-5852-92e1-1448905c44da'::uuid, '99ebe6ff-1e73-58d6-a652-229b9cb33fd7'::uuid, 2, NULL::integer),
            ('062db7ea-128c-5852-92e1-1448905c44da'::uuid, '2dbdc059-ce28-5543-896f-dd51d88ec1a0'::uuid, 3, NULL::integer),
            ('062db7ea-128c-5852-92e1-1448905c44da'::uuid, 'b1643352-d920-59ad-b85f-dc8e26196874'::uuid, 4, NULL::integer),
            ('98c7056d-2bd7-537f-89fa-d817083f66e8'::uuid, '667abd95-cebc-54f0-b865-e96f3ea3d970'::uuid, 0, NULL::integer),
            ('98c7056d-2bd7-537f-89fa-d817083f66e8'::uuid, '51d32524-8d65-5d5f-8591-89caec0f64fe'::uuid, 1, NULL::integer),
            ('98c7056d-2bd7-537f-89fa-d817083f66e8'::uuid, 'e762acbc-bff5-5d13-b1d5-64dac64da3cc'::uuid, 2, NULL::integer),
            ('98c7056d-2bd7-537f-89fa-d817083f66e8'::uuid, '42650ecf-9487-535d-8328-93b2e473cb5f'::uuid, 3, NULL::integer),
            ('98c7056d-2bd7-537f-89fa-d817083f66e8'::uuid, '1c21cb91-381a-5d73-b90e-e9f9ab5d4789'::uuid, 4, NULL::integer),
            ('98c7056d-2bd7-537f-89fa-d817083f66e8'::uuid, 'a7c8381b-6050-571e-b1f7-f4ce2644075e'::uuid, 5, NULL::integer),
            ('98c7056d-2bd7-537f-89fa-d817083f66e8'::uuid, '2501323a-9cfb-52fa-b922-b0327749c364'::uuid, 6, NULL::integer),
            ('98c7056d-2bd7-537f-89fa-d817083f66e8'::uuid, 'a1cffa54-1b37-5555-ac27-17398b3c2923'::uuid, 7, NULL::integer),
            ('98c7056d-2bd7-537f-89fa-d817083f66e8'::uuid, 'f2959604-8139-5cbf-a9b3-2bd3e4365301'::uuid, 8, NULL::integer),
            ('07c725c8-849f-5f61-bf62-7e49975215f0'::uuid, '1860ec57-f62c-5a20-a943-69208d6bf85b'::uuid, 0, NULL::integer),
            ('07c725c8-849f-5f61-bf62-7e49975215f0'::uuid, 'f18e5df5-be41-5bd1-819b-2bd87dfa66e8'::uuid, 1, NULL::integer),
            ('07c725c8-849f-5f61-bf62-7e49975215f0'::uuid, '06cf83f6-98de-54fb-80ca-2bc03ebe4fc8'::uuid, 2, NULL::integer),
            ('07c725c8-849f-5f61-bf62-7e49975215f0'::uuid, '5ade8a19-a78b-5180-9bab-9ba962a55ea3'::uuid, 3, NULL::integer),
            ('07c725c8-849f-5f61-bf62-7e49975215f0'::uuid, '50a09191-ece1-5369-ba67-9bf01d1fba8a'::uuid, 4, NULL::integer),
            ('07c725c8-849f-5f61-bf62-7e49975215f0'::uuid, '1e8dbdd4-cc2d-5b0a-9381-c387bba635ad'::uuid, 5, NULL::integer),
            ('9a1219b2-2179-50e8-8aea-669f9c8e6e92'::uuid, '4ada94af-a4b5-5130-8e45-a996842f2871'::uuid, 0, NULL::integer),
            ('9a1219b2-2179-50e8-8aea-669f9c8e6e92'::uuid, 'c5799efa-c759-5357-a366-429fd5a10f4e'::uuid, 1, NULL::integer),
            ('9a1219b2-2179-50e8-8aea-669f9c8e6e92'::uuid, '15f6d64d-d4b7-591a-b825-d5b961e83139'::uuid, 2, NULL::integer),
            ('9a1219b2-2179-50e8-8aea-669f9c8e6e92'::uuid, 'cda0683e-a258-5812-8dc4-35a73feebbae'::uuid, 3, NULL::integer),
            ('9a1219b2-2179-50e8-8aea-669f9c8e6e92'::uuid, '0aa74fe8-d22d-5585-a35e-898ebdc65b21'::uuid, 4, NULL::integer),
            ('9a1219b2-2179-50e8-8aea-669f9c8e6e92'::uuid, 'cae30be6-6b94-5187-99ac-df9841e3ef08'::uuid, 5, NULL::integer),
            ('9a1219b2-2179-50e8-8aea-669f9c8e6e92'::uuid, 'be8e6e98-fce9-5cd0-83fa-96ed576b7fde'::uuid, 6, NULL::integer),
            ('9a1219b2-2179-50e8-8aea-669f9c8e6e92'::uuid, '9693850f-409a-5196-9224-f392b9d223d4'::uuid, 7, NULL::integer),
            ('9a1219b2-2179-50e8-8aea-669f9c8e6e92'::uuid, '2bdc9a85-d2a1-56b9-9bb2-876dd34b419c'::uuid, 8, NULL::integer),
            ('efc47c2f-1fa7-591f-b11c-0bcf7682672f'::uuid, 'fad4b7ba-17e1-5254-87e2-638656818af4'::uuid, 0, NULL::integer),
            ('efc47c2f-1fa7-591f-b11c-0bcf7682672f'::uuid, '1daa5c8d-a0d6-5ee1-84fd-5a5e58acf91a'::uuid, 1, NULL::integer),
            ('efc47c2f-1fa7-591f-b11c-0bcf7682672f'::uuid, '96f94f75-7448-5435-b62a-d28b2da8cbc5'::uuid, 2, NULL::integer)
        ) AS v(owner_id, skill_id, position, featured_position)
        JOIN skills t ON t.id = v.skill_id;
        INSERT INTO resume_projects (resume_id, project_id, position)
        SELECT v.resume_id, v.project_id, v.position
        FROM (VALUES
            ('027f762a-5da9-5966-b89b-e9d094f3b5c4'::uuid, '671e2a37-792b-54da-a588-89f32916d2b3'::uuid, 0),
            ('027f762a-5da9-5966-b89b-e9d094f3b5c4'::uuid, 'e7f28b06-a916-5c19-8d14-a65db93e3cf8'::uuid, 1),
            ('027f762a-5da9-5966-b89b-e9d094f3b5c4'::uuid, '816410d2-e27e-5c25-a603-6e0104a6d684'::uuid, 2),
            ('027f762a-5da9-5966-b89b-e9d094f3b5c4'::uuid, '5648c9c4-ddd1-5f49-802e-f96062ac16db'::uuid, 3),
            ('027f762a-5da9-5966-b89b-e9d094f3b5c4'::uuid, '45721385-4e4b-53c0-944f-40680c689045'::uuid, 4),
            ('027f762a-5da9-5966-b89b-e9d094f3b5c4'::uuid, 'a008eeac-9ace-5296-81f5-8632d7e55316'::uuid, 5),
            ('027f762a-5da9-5966-b89b-e9d094f3b5c4'::uuid, '0b40108f-e46b-5ceb-af48-622a7c425465'::uuid, 6)
        ) AS v(resume_id, project_id, position)
        JOIN projects t ON t.id = v.project_id;
        INSERT INTO resume_link_refs (owner_id, target_id, position)
        SELECT v.owner_id, v.target_id, v.position
        FROM (VALUES
            ('027f762a-5da9-5966-b89b-e9d094f3b5c4'::uuid, '09cb95da-e423-5531-80d6-b116fcfc1e3d'::uuid, 0),
            ('027f762a-5da9-5966-b89b-e9d094f3b5c4'::uuid, '934565cc-e54d-52d9-907d-b24c9b4a468a'::uuid, 1),
            ('027f762a-5da9-5966-b89b-e9d094f3b5c4'::uuid, '8b6cebb7-c34f-5661-9474-d63693dd3d11'::uuid, 2),
            ('027f762a-5da9-5966-b89b-e9d094f3b5c4'::uuid, 'e966bdb9-509c-5d90-9489-cdad229c1db0'::uuid, 3)
        ) AS v(owner_id, target_id, position)
        JOIN links t ON t.id = v.target_id;
        INSERT INTO resume_contacts (owner_id, target_id, position)
        SELECT v.owner_id, v.target_id, v.position
        FROM (VALUES
            ('027f762a-5da9-5966-b89b-e9d094f3b5c4'::uuid, '6a64e78f-572c-5070-b100-9e1e0e156430'::uuid, 0)
        ) AS v(owner_id, target_id, position)
        JOIN contacts t ON t.id = v.target_id;
        changed := true;
    END IF;

    IF changed THEN
        INSERT INTO cache_invalidation_jobs (id, attempts, available_at, last_error)
        VALUES (gen_random_uuid(), 0, now(), '');
    END IF;
END;
$portfolio_seed$;

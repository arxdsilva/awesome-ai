<!-- generated, do not edit: change entries/ and run "go run ./cmd/awesome generate" -->
# Awesome AI

A curated list of AI projects and AI skills. It feeds https://arxdsilva.com/ai.
To add or fix an entry, read [CONTRIBUTING.md](CONTRIBUTING.md). The code is MIT
licensed ([LICENSE](LICENSE)); the entries and generated files are CC0-1.0
([LICENSE-DATA](LICENSE-DATA)).

## Status

- using: Arthur uses it.
- tested: Arthur tried it.
- listed: it meets the criteria. Arthur has not tested it.

## Contents

- [Projects](#projects)
  - [Models and model providers](#models-and-model-providers) (5)
  - [Assistants and chat apps](#assistants-and-chat-apps) (5)
  - [Coding agents and dev tools](#coding-agents-and-dev-tools) (9)
  - [Agent frameworks and automation](#agent-frameworks-and-automation) (7)
  - [MCP servers and integrations](#mcp-servers-and-integrations) (6)
  - [RAG, search and vector databases](#rag-search-and-vector-databases) (5)
  - [Training, fine-tuning and datasets](#training-fine-tuning-and-datasets) (5)
  - [Inference, serving and local AI](#inference-serving-and-local-ai) (6)
  - [Evals, observability and security](#evals-observability-and-security) (5)
  - [Image, video and design](#image-video-and-design) (5)
  - [Voice, audio and music](#voice-audio-and-music) (5)
  - [Productivity, research and business](#productivity-research-and-business) (5)
- [Skills](#skills)
  - [Engineering](#engineering) (8)
  - [Data and analysis](#data-and-analysis) (4)
  - [Writing and content](#writing-and-content) (4)
  - [Marketing and sales](#marketing-and-sales) (5)
  - [Design and media](#design-and-media) (5)
  - [Documents and office work](#documents-and-office-work) (4)
  - [Research and learning](#research-and-learning) (4)
  - [Security and ops](#security-and-ops) (4)

## Licenses

| License | Projects | Skills |
| --- | --- | --- |
| MIT | 24 | 19 |
| Apache-2.0 | 25 | 15 |
| Closed source | 10 | 0 |
| CC-BY-SA-4.0 | 0 | 2 |
| Custom license | 2 | 0 |
| MIT AND Apache-2.0 | 2 | 0 |
| Apache-2.0 AND AGPL-3.0 | 1 | 0 |
| BSD-3-Clause | 1 | 0 |
| Elastic-2.0 | 1 | 0 |
| GPL-3.0 | 1 | 0 |
| License unclear | 0 | 1 |
| MPL-2.0 | 0 | 1 |
| PostgreSQL | 1 | 0 |

## Projects

### Models and model providers

- [Gemma](<https://github.com/google-deepmind/gemma>): Google DeepMind's library for using and fine-tuning its Gemma open-weight models. The license here covers the library.
  <br>Status: listed · License: Apache-2.0 · Pricing: Free · For: Developers, Researchers
- [gpt-oss](<https://github.com/openai/gpt-oss>): OpenAI's open-weight reasoning models, in 120b and 20b sizes, with reference code to run them.
  <br>Status: listed · License: Apache-2.0 · Pricing: Free · For: Developers, Researchers
- [Mistral Inference](<https://github.com/mistralai/mistral-inference>): Mistral AI's minimal code for running its open models. The license here covers the code, and each model has its own.
  <br>Status: listed · License: Apache-2.0 · Pricing: Free · For: Developers, Researchers
- [Qwen3](<https://github.com/QwenLM/Qwen3>): Alibaba's family of open-weight language models, with guides for running and fine-tuning them.
  <br>Status: listed · License: Apache-2.0 (Stated in the README; each model has its own license file.) · Pricing: Free · For: Developers, Researchers
- [Transformers](<https://github.com/huggingface/transformers>): Hugging Face's Python library for loading, running and training models for text, images, audio and video.
  <br>Status: listed · License: Apache-2.0 · Pricing: Free · For: Developers, Researchers

### Assistants and chat apps

- [AnythingLLM](<https://github.com/Mintplex-Labs/anything-llm>): A desktop and self-hosted app for chatting with your documents and running agents.
  <br>Status: listed · License: MIT · Pricing: Free and paid plans · For: Everyone
- [ChatGPT](<https://chatgpt.com>): OpenAI's assistant for chat, search, images, files and voice. There is a free plan and several paid ones.
  <br>Status: listed · License: Closed source · Pricing: Free and paid plans · For: Everyone
- [Claude](<https://claude.com>): Anthropic's assistant for writing, analysis, code and files. There is a free plan and several paid ones.
  <br>Status: listed · License: Closed source · Pricing: Free and paid plans · For: Everyone
- [LibreChat](<https://github.com/danny-avila/LibreChat>): A self-hosted chat app for several model providers, with agents, shared projects and artifacts.
  <br>Status: listed · License: MIT · Pricing: Free · For: Developers, Business
- [Open WebUI](<https://github.com/open-webui/open-webui>): A self-hosted chat interface that works offline, with local models through Ollama or any API that follows the OpenAI format.
  <br>Status: listed · License: Custom license (Open WebUI License: BSD-style terms plus limits on removing its branding.) · Pricing: Free and paid plans · For: Developers, Business

### Coding agents and dev tools

- [agent-office](<https://github.com/arxdsilva/agent-office>): A desktop app that keeps projects, sessions, memory and tasks in one encrypted local place for all your coding agents.
  <br>Status: listed · License: MIT · Pricing: Free · For: Developers · Made by Arthur
- [Aider](<https://github.com/Aider-AI/aider>): Pair programming with a language model in the terminal, on a new or existing codebase.
  <br>Status: listed · License: Apache-2.0 · Pricing: Free · For: Developers
- [Claude Code](<https://github.com/anthropics/claude-code>): Anthropic's coding agent. It edits code, runs commands and handles git from the terminal or an IDE, and comes with paid Claude plans.
  <br>Status: listed · License: Closed source · Pricing: Paid · For: Developers
- [Cline](<https://github.com/cline/cline>): An open source coding agent for the IDE, terminal and desktop that asks for approval before it uses tools.
  <br>Status: listed · License: Apache-2.0 · Pricing: Free and paid plans · For: Developers
- [Codex CLI](<https://github.com/openai/codex>): OpenAI's coding agent for the terminal, IDE and desktop. The code is open, and ChatGPT's free plan includes limited use.
  <br>Status: listed · License: Apache-2.0 · Pricing: Free and paid plans · For: Developers
- [Cursor](<https://cursor.com>): A code editor built around AI agents, chat and completions. The free plan has limited use.
  <br>Status: listed · License: Closed source · Pricing: Free and paid plans · For: Developers
- [loops](<https://github.com/arxdsilva/ai-loops>): A plugin for coding agents that takes a ticket through research, planning, building and testing to a pull request with proof.
  <br>Status: listed · License: MIT · Pricing: Free · For: Developers · Made by Arthur
- [opencode](<https://github.com/anomalyco/opencode>): An open source coding agent for the terminal.
  <br>Status: listed · License: MIT · Pricing: Free and paid plans · For: Developers
- [OpenHands](<https://github.com/OpenHands/OpenHands>): A self-hosted control center for running coding agents locally, in containers or in the cloud.
  <br>Status: listed · License: MIT · Pricing: Free and paid plans · For: Developers

### Agent frameworks and automation

- [ADK for Go](<https://github.com/google/adk-go>): Google's Agent Development Kit for Go: a code-first way to build, evaluate and deploy agents.
  <br>Status: listed · License: Apache-2.0 · Pricing: Free · For: Developers
- [CrewAI](<https://github.com/crewAIInc/crewAI>): A Python framework for teams of role-based agents and event-driven flows.
  <br>Status: listed · License: MIT · Pricing: Free and paid plans · For: Developers
- [LangGraph](<https://github.com/langchain-ai/langgraph>): A low-level framework for building long-running agents that keep state.
  <br>Status: listed · License: MIT · Pricing: Free · For: Developers
- [Microsoft Agent Framework](<https://github.com/microsoft/agent-framework>): Microsoft's framework for agents and multi-agent workflows in Python and .NET, with a separate Go SDK.
  <br>Status: listed · License: MIT · Pricing: Free · For: Developers
- [n8n](<https://github.com/n8n-io/n8n>): A visual workflow builder with AI agents and over 1,500 integrations, self-hosted or in the cloud. The source is public, with limits on commercial use.
  <br>Status: listed · License: Custom license (Sustainable Use License: internal and non-commercial use. Files marked .ee need an enterprise license.) · Pricing: Free and paid plans · For: Developers, Business
- [OpenAI Agents SDK](<https://github.com/openai/openai-agents-python>): A lightweight Python framework for multi-agent workflows with tools, guardrails and handoffs. It also works with other providers' models.
  <br>Status: listed · License: MIT · Pricing: Free · For: Developers
- [Pydantic AI](<https://github.com/pydantic/pydantic-ai>): A typed Python SDK for agents that lets you switch model providers without rewriting the agent.
  <br>Status: listed · License: MIT · Pricing: Free · For: Developers

### MCP servers and integrations

- [Context7](<https://github.com/upstash/context7>): Gives coding agents current documentation for the libraries they use.
  <br>Status: listed · License: MIT · Pricing: Free and paid plans · For: Developers
- [GitHub MCP Server](<https://github.com/github/github-mcp-server>): GitHub's own server for letting an agent read code and work with issues, pull requests and Actions.
  <br>Status: listed · License: MIT · Pricing: Free · For: Developers
- [MCP Go SDK](<https://github.com/modelcontextprotocol/go-sdk>): The official Go SDK for writing MCP servers and clients.
  <br>Status: listed · License: MIT AND Apache-2.0 (Moving from MIT to Apache-2.0; some older code is still MIT. Docs are CC-BY-4.0.) · Pricing: Free · For: Developers
- [MCP reference servers](<https://github.com/modelcontextprotocol/servers>): Small example servers from the MCP maintainers, meant for learning the protocol and not for production.
  <br>Status: listed · License: MIT AND Apache-2.0 (Moving from MIT to Apache-2.0; some older code is still MIT. Docs are CC-BY-4.0.) · Pricing: Free · For: Developers
- [Playwright MCP](<https://github.com/microsoft/playwright-mcp>): Microsoft's server for browser automation. The agent reads the page as an accessibility tree, so it needs no screenshots.
  <br>Status: listed · License: Apache-2.0 · Pricing: Free · For: Developers
- [pREST](<https://github.com/prest/prest>): Turns a PostgreSQL or MySQL database into a REST API and a read-only MCP endpoint, with no backend code.
  <br>Status: listed · License: MIT · Pricing: Free · For: Developers · Made by Arthur

### RAG, search and vector databases

- [Chroma](<https://github.com/chroma-core/chroma>): A search database for AI apps with a small API. It runs locally or as a hosted service.
  <br>Status: listed · License: Apache-2.0 · Pricing: Free and paid plans · For: Developers
- [Milvus](<https://github.com/milvus-io/milvus>): A distributed vector database written in Go and C++, built for large collections.
  <br>Status: listed · License: Apache-2.0 · Pricing: Free and paid plans · For: Developers
- [pgvector](<https://github.com/pgvector/pgvector>): A Postgres extension for vector similarity search, so embeddings live next to the rest of your data.
  <br>Status: listed · License: PostgreSQL · Pricing: Free · For: Developers
- [Qdrant](<https://github.com/qdrant/qdrant>): A vector database and similarity search engine that can store and filter on extra data for each vector.
  <br>Status: listed · License: Apache-2.0 · Pricing: Free and paid plans · For: Developers
- [Weaviate](<https://github.com/weaviate/weaviate>): A vector database that combines similarity search with keyword filters. Some enterprise features have a separate license.
  <br>Status: listed · License: BSD-3-Clause (The wl folder has an enterprise license.) · Pricing: Free and paid plans · For: Developers

### Training, fine-tuning and datasets

- [Axolotl](<https://github.com/axolotl-ai-cloud/axolotl>): A fine-tuning framework for language models, including LoRA, QLoRA and full training.
  <br>Status: listed · License: Apache-2.0 · Pricing: Free · For: Developers, Researchers
- [Hugging Face Datasets](<https://github.com/huggingface/datasets>): A Python library for loading public datasets in one line and preparing your own.
  <br>Status: listed · License: Apache-2.0 · Pricing: Free · For: Developers, Researchers
- [LlamaFactory](<https://github.com/hiyouga/LlamaFactory>): Fine-tunes more than 100 language models from a command line or a web page, without writing code.
  <br>Status: listed · License: Apache-2.0 · Pricing: Free · For: Developers, Researchers
- [TRL](<https://github.com/huggingface/trl>): Hugging Face's library for post-training models with methods such as SFT, GRPO and DPO.
  <br>Status: listed · License: Apache-2.0 · Pricing: Free · For: Developers, Researchers
- [Unsloth](<https://github.com/unslothai/unsloth>): Runs and trains models on your own machine, from a desktop app or from code.
  <br>Status: listed · License: Apache-2.0 AND AGPL-3.0 (The core package is Apache-2.0. The desktop app and Studio UI are AGPL-3.0.) · Pricing: Free · For: Developers, Researchers

### Inference, serving and local AI

- [Jan](<https://github.com/janhq/jan>): A desktop app for downloading open models and chatting with them on your own computer.
  <br>Status: listed · License: Apache-2.0 · Pricing: Free · For: Everyone
- [LiteLLM](<https://github.com/BerriAI/litellm>): A gateway and Python SDK for calling over 100 model providers in the OpenAI format. The enterprise folder has a separate license.
  <br>Status: listed · License: MIT (The enterprise folder has its own license.) · Pricing: Free and paid plans · For: Developers, Business
- [llama.cpp](<https://github.com/ggml-org/llama.cpp>): Runs language models with little setup on a wide range of hardware, from laptops to servers.
  <br>Status: listed · License: MIT · Pricing: Free · For: Developers
- [Ollama](<https://github.com/ollama/ollama>): Downloads and runs open models on your computer, with a cloud option.
  <br>Status: listed · License: MIT · Pricing: Free and paid plans · For: Everyone
- [SGLang](<https://github.com/sgl-project/sglang>): A serving framework for language, vision-language and diffusion models at large scale.
  <br>Status: listed · License: Apache-2.0 · Pricing: Free · For: Developers
- [vLLM](<https://github.com/vllm-project/vllm>): A library and server for serving language models to many users at once.
  <br>Status: listed · License: Apache-2.0 · Pricing: Free · For: Developers

### Evals, observability and security

- [DeepEval](<https://github.com/confident-ai/deepeval>): A Python framework for writing tests for AI apps, in a style close to Pytest.
  <br>Status: listed · License: Apache-2.0 · Pricing: Free · For: Developers
- [garak](<https://github.com/NVIDIA/garak>): NVIDIA's scanner for weaknesses in language models, such as prompt injection, data leaks and jailbreaks.
  <br>Status: listed · License: Apache-2.0 · Pricing: Free · For: Developers, Researchers
- [Langfuse](<https://github.com/langfuse/langfuse>): Traces, evaluates and tracks the cost of AI apps, in the cloud or self-hosted. The enterprise folders have a separate license.
  <br>Status: listed · License: MIT (The enterprise folders have their own license.) · Pricing: Free and paid plans · For: Developers, Business
- [Phoenix](<https://github.com/Arize-ai/phoenix>): Traces agent runs and scores them with evaluators and human feedback. The source is public, but you can't offer it as a hosted service.
  <br>Status: listed · License: Elastic-2.0 · Pricing: Free · For: Developers
- [promptfoo](<https://github.com/promptfoo/promptfoo>): A command line tool for testing prompts and red-teaming AI apps. It is now part of OpenAI and still open source.
  <br>Status: listed · License: MIT · Pricing: Free and paid plans · For: Developers

### Image, video and design

- [ComfyUI](<https://github.com/Comfy-Org/ComfyUI>): A node-based editor for generating images, video, 3D and audio with open models.
  <br>Status: listed · License: GPL-3.0 · Pricing: Free and paid plans · For: Developers, Creators
- [Diffusers](<https://github.com/huggingface/diffusers>): Hugging Face's Python library for running and training diffusion models.
  <br>Status: listed · License: Apache-2.0 · Pricing: Free · For: Developers, Researchers
- [InvokeAI](<https://github.com/invoke-ai/InvokeAI>): An image and video studio that runs on your own hardware, with a layered canvas and masking.
  <br>Status: listed · License: Apache-2.0 · Pricing: Free · For: Creators
- [Midjourney](<https://www.midjourney.com>): An image generator sold by subscription. The website has no free trial.
  <br>Status: listed · License: Closed source · Pricing: Paid · For: Creators
- [Runway](<https://runway.com>): Tools for generating and editing AI video. The free plan has 125 credits that don't renew.
  <br>Status: listed · License: Closed source · Pricing: Free and paid plans · For: Creators, Business

### Voice, audio and music

- [ElevenLabs](<https://elevenlabs.io>): Text to speech, transcription, sound effects and music. A commercial license starts with the paid plans.
  <br>Status: listed · License: Closed source · Pricing: Free and paid plans · For: Developers, Creators, Business
- [faster-whisper](<https://github.com/SYSTRAN/faster-whisper>): A rewrite of Whisper for faster transcription. Its authors report up to four times the speed at the same accuracy.
  <br>Status: listed · License: MIT · Pricing: Free · For: Developers
- [Suno](<https://suno.com>): Makes full songs from a text prompt. Songs from the free plan can't be used commercially.
  <br>Status: listed · License: Closed source · Pricing: Free and paid plans · For: Creators
- [Whisper](<https://github.com/openai/whisper>): OpenAI's speech recognition model. It transcribes many languages, translates speech and identifies the language.
  <br>Status: listed · License: MIT · Pricing: Free · For: Developers, Researchers
- [whisper.cpp](<https://github.com/ggml-org/whisper.cpp>): Whisper in plain C and C++ with no dependencies, tuned for Apple Silicon and other hardware.
  <br>Status: listed · License: MIT · Pricing: Free · For: Developers

### Productivity, research and business

- [Docling](<https://github.com/docling-project/docling>): Turns PDF, Office, HTML, image and audio files into structured data that AI tools can use.
  <br>Status: listed · License: MIT · Pricing: Free · For: Developers, Researchers
- [GPT Researcher](<https://github.com/assafelovic/gpt-researcher>): An agent that researches a question on the web or in local files and writes a report with citations.
  <br>Status: listed · License: Apache-2.0 · Pricing: Free · For: Developers, Researchers
- [MarkItDown](<https://github.com/microsoft/markitdown>): Microsoft's Python tool for converting files to Markdown for language models.
  <br>Status: listed · License: MIT · Pricing: Free · For: Developers
- [NotebookLM](<https://notebooklm.google.com>): Google's research notebook that answers from the sources you add. Google AI plans raise its limits.
  <br>Status: listed · License: Closed source · Pricing: Free and paid plans · For: Everyone
- [Perplexity](<https://www.perplexity.ai>): A search engine that writes answers with citations. The free plan has a small number of advanced searches.
  <br>Status: listed · License: Closed source · Pricing: Free and paid plans · For: Everyone

## Skills

### Engineering

- [Code review and quality](<https://github.com/addyosmani/agent-skills/tree/main/skills/code-review-and-quality>): Reviews a change from several angles before it is merged.
  <br>Status: listed · License: MIT · Agents: Claude Code, Codex, Cursor, GitHub Copilot, Cline · For: Developers
- [MCP builder](<https://github.com/anthropics/skills/tree/main/skills/mcp-builder>): A guide for building MCP servers in Python or TypeScript.
  <br>Status: listed · License: Apache-2.0 · Agents: Claude, Claude Code · For: Developers
- [Postgres best practices](<https://github.com/supabase/agent-skills/tree/main/skills/supabase-postgres-best-practices>): Supabase's rules for schema design, migrations and queries, for Postgres running anywhere.
  <br>Status: listed · License: MIT · Agents: Claude Code, GitHub Copilot, Cursor, Cline · For: Developers
- [React best practices](<https://github.com/vercel-labs/agent-skills/tree/main/skills/react-best-practices>): Vercel's performance guidelines for writing and reviewing React and Next.js code.
  <br>Status: listed · License: MIT (Stated in the README; the repo has no license file.) · Agents: Claude Code, Codex, Cursor, OpenCode · For: Developers
- [Systematic debugging](<https://github.com/obra/superpowers/tree/main/skills/systematic-debugging>): Makes the agent find the cause of a bug before it proposes a fix.
  <br>Status: listed · License: MIT · Agents: Claude Code, Codex, Cursor · For: Developers
- [Terraform style guide](<https://github.com/hashicorp/agent-skills/tree/main/plugins/terraform/skills/terraform-style-guide>): Writes and reviews Terraform code using HashiCorp's own style conventions.
  <br>Status: listed · License: MPL-2.0 · Agents: Claude Code, GitHub Copilot, Cursor, OpenCode · For: Developers
- [Test-driven development](<https://github.com/obra/superpowers/tree/main/skills/test-driven-development>): Makes the agent write a failing test before it writes the code.
  <br>Status: listed · License: MIT · Agents: Claude Code, Codex, Cursor · For: Developers
- [Web app testing](<https://github.com/anthropics/skills/tree/main/skills/webapp-testing>): Tests local web apps with Playwright, including screenshots and browser logs.
  <br>Status: listed · License: Apache-2.0 · Agents: Claude, Claude Code · For: Developers

### Data and analysis

- [Exploratory data analysis](<https://github.com/K-Dense-AI/scientific-agent-skills/tree/main/skills/exploratory-data-analysis>): Profiles scientific data files on your machine and checks for missing values, outliers and leakage.
  <br>Status: listed · License: MIT · Agents: Claude Code, Codex, Cursor, Gemini CLI, Google Antigravity · For: Business, Researchers
- [Hugging Face datasets](<https://github.com/huggingface/skills/tree/main/skills/huggingface-datasets>): Reads, searches and filters datasets through the Hugging Face Dataset Viewer API.
  <br>Status: listed · License: Apache-2.0 · Agents: Claude Code, Codex, Cursor, Gemini CLI · For: Developers, Researchers
- [Scientific visualization](<https://github.com/K-Dense-AI/scientific-agent-skills/tree/main/skills/scientific-visualization>): Makes and checks figures for papers with Matplotlib, Seaborn or Plotly.
  <br>Status: listed · License: MIT · Agents: Claude Code, Codex, Cursor, Gemini CLI, Google Antigravity · For: Researchers
- [Statistical analysis](<https://github.com/K-Dense-AI/scientific-agent-skills/tree/main/skills/statistical-analysis>): Helps choose a statistical test, check its assumptions and report the result in APA style.
  <br>Status: listed · License: MIT · Agents: Claude Code, Codex, Cursor, Gemini CLI, Google Antigravity · For: Researchers

### Writing and content

- [Doc co-authoring](<https://github.com/anthropics/skills/tree/main/skills/doc-coauthoring>): Walks you through writing a proposal, spec or decision doc, then checks that it works for a new reader.
  <br>Status: listed · License: License unclear (The skill has no license file, and the repo says only that many of its skills are Apache-2.0.) · Agents: Claude, Claude Code · For: Developers, Business
- [Humanizer](<https://github.com/blader/humanizer/tree/main/skills/humanizer>): Rewrites AI-sounding prose so it reads like the writer, without changing what it says.
  <br>Status: listed · License: MIT · Agents: Claude Code, Codex, Cursor, Claude · For: Everyone
- [Internal comms](<https://github.com/anthropics/skills/tree/main/skills/internal-comms>): Templates for status reports, leadership updates, newsletters and incident reports.
  <br>Status: listed · License: Apache-2.0 · Agents: Claude, Claude Code · For: Business
- [Writing guidelines](<https://github.com/vercel-labs/agent-skills/tree/main/skills/writing-guidelines>): Reviews docs and prose against Vercel's writing handbook.
  <br>Status: listed · License: MIT (Stated in the README; the repo has no license file.) · Agents: Claude Code, Codex, Cursor, OpenCode · For: Developers, Creators

### Marketing and sales

- [Cold email](<https://github.com/coreyhaines31/marketingskills/tree/main/skills/cold-email>): Writes B2B outbound emails and follow-ups, and checks sending setup.
  <br>Status: listed · License: MIT · Agents: Claude Code, Codex, Cursor, Windsurf · For: Business
- [Conversion optimization](<https://github.com/coreyhaines31/marketingskills/tree/main/skills/cro>): Finds what to change first on a page or form that isn't converting.
  <br>Status: listed · License: MIT · Agents: Claude Code, Codex, Cursor, Windsurf · For: Business
- [Copywriting](<https://github.com/coreyhaines31/marketingskills/tree/main/skills/copywriting>): Writes and rewrites copy for home, landing, pricing and feature pages.
  <br>Status: listed · License: MIT · Agents: Claude Code, Codex, Cursor, Windsurf · For: Creators, Business
- [Paid ads](<https://github.com/coreyhaines31/marketingskills/tree/main/skills/ads>): Plans and fixes paid campaigns on Google, Meta and LinkedIn.
  <br>Status: listed · License: MIT · Agents: Claude Code, Codex, Cursor, Windsurf · For: Business
- [SEO audit](<https://github.com/coreyhaines31/marketingskills/tree/main/skills/seo-audit>): Diagnoses why a page doesn't rank or why traffic dropped, from technical setup to page titles.
  <br>Status: listed · License: MIT · Agents: Claude Code, Codex, Cursor, Windsurf · For: Creators, Business

### Design and media

- [Algorithmic art](<https://github.com/anthropics/skills/tree/main/skills/algorithmic-art>): Makes generative art with p5.js, with settings you can change.
  <br>Status: listed · License: Apache-2.0 · Agents: Claude, Claude Code · For: Creators
- [Canvas design](<https://github.com/anthropics/skills/tree/main/skills/canvas-design>): Makes posters and other static art as PNG or PDF files.
  <br>Status: listed · License: Apache-2.0 · Agents: Claude, Claude Code · For: Creators
- [Frontend design](<https://github.com/anthropics/skills/tree/main/skills/frontend-design>): Guides visual choices for new or existing interfaces so they don't look like a template.
  <br>Status: listed · License: Apache-2.0 · Agents: Claude, Claude Code · For: Developers, Creators
- [Stitch design](<https://github.com/google-labs-code/stitch-skills/tree/main/plugins/stitch-design/skills/generate-design>): Generates and edits app screens with Google Stitch. It needs the Stitch MCP server. The command lets you pick from all 16 Stitch skills.
  <br>Status: listed · License: Apache-2.0 · Agents: Google Antigravity, Claude Code, Codex, Cursor, GitHub Copilot, OpenCode · For: Developers, Creators
- [Web design guidelines](<https://github.com/vercel-labs/agent-skills/tree/main/skills/web-design-guidelines>): Checks interface code against Vercel's guidelines, including accessibility.
  <br>Status: listed · License: MIT (Stated in the README; the repo has no license file.) · Agents: Claude Code, Codex, Cursor, OpenCode · For: Developers, Creators

### Documents and office work

- [Excel spreadsheets](<https://github.com/anthropics/skills/tree/main/skills/xlsx>): Creates, cleans and edits spreadsheets, including formulas and charts.
  <br>Status: listed · License: Apache-2.0 · Agents: Claude, Claude Code · For: Everyone
- [PDF files](<https://github.com/anthropics/skills/tree/main/skills/pdf>): Reads, merges, splits, fills and creates PDF files.
  <br>Status: listed · License: Apache-2.0 · Agents: Claude, Claude Code · For: Everyone
- [PowerPoint decks](<https://github.com/anthropics/skills/tree/main/skills/pptx>): Creates, reads and edits PowerPoint files.
  <br>Status: listed · License: Apache-2.0 · Agents: Claude, Claude Code · For: Everyone
- [Word documents](<https://github.com/anthropics/skills/tree/main/skills/docx>): Creates, reads and edits Word files.
  <br>Status: listed · License: Apache-2.0 · Agents: Claude, Claude Code · For: Everyone

### Research and learning

- [Citation management](<https://github.com/K-Dense-AI/scientific-agent-skills/tree/main/skills/citation-management>): Finds papers, checks citations and writes BibTeX entries.
  <br>Status: listed · License: MIT · Agents: Claude Code, Codex, Cursor, Gemini CLI, Google Antigravity · For: Researchers
- [Hugging Face papers](<https://github.com/huggingface/skills/tree/main/skills/huggingface-papers>): Reads and summarizes AI papers from Hugging Face or arXiv links.
  <br>Status: listed · License: Apache-2.0 · Agents: Claude Code, Codex, Cursor, Gemini CLI · For: Developers, Researchers
- [Literature review](<https://github.com/K-Dense-AI/scientific-agent-skills/tree/main/skills/literature-review>): Searches PubMed, arXiv and other sources and writes a systematic or narrative review.
  <br>Status: listed · License: MIT · Agents: Claude Code, Codex, Cursor, Gemini CLI, Google Antigravity · For: Researchers
- [Peer review](<https://github.com/K-Dense-AI/scientific-agent-skills/tree/main/skills/peer-review>): Drafts a structured review of a manuscript, with checks on methods and statistics.
  <br>Status: listed · License: MIT · Agents: Claude Code, Codex, Cursor, Gemini CLI, Google Antigravity · For: Researchers

### Security and ops

- [Differential review](<https://github.com/trailofbits/skills/tree/main/plugins/differential-review/skills/differential-review>): Trail of Bits' security review of a code change, including who calls the code and what its tests cover.
  <br>Status: listed · License: CC-BY-SA-4.0 · Agents: Claude Code, Codex · For: Developers
- [False positive check](<https://github.com/trailofbits/skills/tree/main/plugins/fp-check/skills/fp-check>): Decides whether a suspected security bug is real, with evidence for each verdict.
  <br>Status: listed · License: CC-BY-SA-4.0 · Agents: Claude Code, Codex · For: Developers
- [GitHub Actions security review](<https://github.com/getsentry/skills/tree/main/skills/gha-security-review>): Checks GitHub Actions workflows for injection, stolen credentials and unsafe triggers.
  <br>Status: listed · License: Apache-2.0 · Agents: Claude Code, Cursor, Cline, GitHub Copilot · For: Developers
- [Skill scanner](<https://github.com/getsentry/skills/tree/main/skills/skill-scanner>): Checks whether another agent skill is safe to install.
  <br>Status: listed · License: Apache-2.0 · Agents: Claude Code, Cursor, Cline, GitHub Copilot · For: Everyone

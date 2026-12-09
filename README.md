# Adeo Chat Assistant

An AI-powered assistant that connects LLMs with enterprise systems through the Model Context Protocol (MCP). It provides a conversational interface for interacting with business applications and performing tasks using integrated tools.

The project is designed to be modular and extensible, allowing new business capabilities and enterprise integrations to be added without tightly coupling them to the chat application.

## Features

- **Conversational interface** – Interact with the assistant through chat.
- **MCP tool integration** – Discover and execute tools exposed by MCP servers.
- **Agent workflow** – Use LLM reasoning and available tools to handle user requests.
- **Dynamic action catalog** – Generate user-friendly actions and prompts from available tools.
- **Conversation management** – Create, view, and delete conversations, with message history.
- **Modular architecture** – Organize capabilities into business modules such as Leave Management, Profile Information, and Workflow Approvals.
- **Enterprise integration** – Connect with enterprise applications and services through MCP.

## Technology Stack

| Layer              | Technology                   |
| ------------------ | ---------------------------- |
| Frontend           | SvelteKit, TypeScript        |
| Backend            | Go                           |
| AI / LLM           | LiteLLM                      |
| Tool integration   | Model Context Protocol (MCP) |
| Data storage       | Oracle ATP through ORDS      |

## Architecture

The application follows a frontend/backend architecture.

- **Frontend:** Provides the chat interface, conversation navigation, and dynamically generated action suggestions.
- **Backend:** Handles chat requests, coordinates the agent workflow, manages MCP tools, and communicates with the LLM.
- **MCP servers:** Expose tools that allow the assistant to interact with external business systems.
- **LLM:** Interprets user requests, determines when tools are needed, and generates responses.
- **Database:** Stores conversations, messages, and the generated action catalog through Oracle REST Data Services (ORDS).

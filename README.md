<p align="center">
  <img src="demo/demo.gif" alt="Demo" width="100%" />
</p>

# Entities Relationship

A microservices-based system for discovering direct and indirect relationships between entities (artists, people, provinces, cities, etc.) in viet nam and visualizing their connections as a graph.
The system focuses on scalable graph traversal, fast search performance, and real-time updates across services.

## Overview

The Entities Relationship System allows users to find connections between any two entities, even when the relationship is indirect (e.g., two singers share the same hometown).
The system includes:

- A distributed microservice backend built with Golang
- Graph data stored in PostgreSQL + cached in Redis
- A Trie-based search engine and BFS for finding paths between two entities
- Inter-service communication using gRPC and Kafka
- A lightweight frontend built using React/Next.js
- Real-time notifications via WebSocket

## Key Features

- Entity & Relationship Management: CRUD operations with typed relationships and metadata.
- Graph Traversal Engine (BFS/DFS): Finds relationship paths or multi-path relationships between two entities.
- Search Engine (Trie): auto-suggestion based on entity names.
- Microservices Architecture: Gateway, Entity Service, ERD Service, Search Service (for entities suggesting), SP (Search Path) Service, Notification Service.
- Real-time Updates: Kafka broadcasts change events; WebSocket pushes results to the user instantly.
- Frontend Visualization: Dynamic graph rendering for relationship exploration.
- Performance Aim: Handles 5,00–1,000 relationship queries per second


# High-Level Design

## Architecture Overview
<p align="center">
  <img src="demo/er_hld.png" alt="Demo" width="100%" />
</p>

## Services
| Service                  | Description                                |
| ------------------------ | ------------------------------------------ |
| **API Gateway**          | Entry point, routing, rate-limit     |                    
| **ERD Service**          | Manage relationships, Manage entity metadata|
| **Search Service**       | Name-based search, suggestion              |
| **SP Service**           | BFS/DFS traversal, find relationship paths           |
| **Notification Service** | Push real-time updates to user             |

# Define Data Model
### entities table
- id (UUID PK)
- name (indexed)
- description
- wiki_link
- created_at
- updated_at

### relationships table
- id (UUID PK)
- source_id (FK)
- target_id (Fk)
- google_link
- created_at
- updated_at

# API Design

### Suggest entiy name
- GET api/v1/suggest?domain=&keyword=&imit=

### Search ralationship paths of two entities
- GET api/v1/srp/search?entity_one=&entity_two=

# Low-Level Design
## Search Service
### Entity Names Trie
- The Entity Names Trie is a data structure used to store the names of entities.
- This data structure is synchronized with information from the Entities Table in PostgreSQL through a CDC mechanism, which will be explained later.
### Suggest flow

## SP Service
### ERGGraph
- ERDGraph is a map-based data structure stored in Redis, responsible for maintaining the entire entities relationship graph.
- The information for the entities relationship graph is synchronized from the Relationships table stored in PostgreSQL through a CDC (Change Data Capture) mechanism, as explained later.

### Search relationship paths flow
<p align="center">
  <img src="demo/sp_query_handling.png" alt="Demo" width="100%" />
</p>
- When the SP service receives a query to find the relationship between two entities (1), it responds to the user with the WebSocket server information, the requestID, and the message “Finding Relationship Processing” (3) so the client can connect and await the result (3.1).
After that, the finding task is pushed into the worker pool (4) to perform the search in the ERDGraph using the BFS algorithm.
The resulting path is then pushed into the message queue (5), allowing the Notification service to receive it and send it to the client (6).

## Notification Service
### Reponse Search Relationship Paths to User Flow
<p align="center">
  <img src="demo/spevent_handling_flow.png" alt="Demo" width="100%" />
</p>

- The Notification Service consists of two components: the SPEvents Handler and the WSClients Handler. These two components work together to handle sending Search Relationship Path data to clients as follows:
    - After receiving an SPEvent Result from the SP Service, the SPEvents Handler checks whether this SPEvent has a RequestID in the SPEventMap. If it does, the SPEvent is stored in the SPEventMap; otherwise, it is sent to the client via WebSocket (if a connection to the WebSocket server already exists). If no connection exists yet, the SPEvent is still stored in the SPEventMap.
    - Next is the WSClients Handler. After receiving a WebSocket connection from a client, it checks whether the RequestID of this connection is already stored in the SPEventMap. If it exists, the WSClients Handler creates a 'Sending SP Result' task to send the data to the client. Otherwise, the WSClients Handler stores this connection in the WSClientMap.

# Change Data Capture (CDC)
<p align="center">
  <img src="demo/cdc.png" alt="Demo" width="100%" />
</p>

- All changes in the Relationship and Entities Tables for actions such as Insert, Update, and Delete are processed by the WAL Logs Handler to generate DBEvents. These events are then synchronized to users via a Message Queue.
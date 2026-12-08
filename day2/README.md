# Task Manager
### Imagine a task have below fields:

    ID          
    Title       
    Description 
    Status      
    Priority    
    CreatedAt
    UpdatedAt/media/ali/ADATA HD710 PRO/calss/devops/Anisa/Anisa/OpenStack

## Milestone 1 — Basic CRUD

### Implement Create, Get, List, Update, and Delete.

**Requirements:**
- IDs must be unique.
- Titles cannot be empty.
- Every task must have a valid status.(BACKLOG -> IN_PROGRESS -> REVIEW -> DONE)
- Priority: LOW, MEDIUM, HIGH.
- Prevent updating a completed task.
- Deleting a nonexistent task should return an error.
- Return meaningful errors for invalid operations.
- Save data in-memory
# PROJECT: OS LEVEL MCP - CASTILLIO -  WORKING WITHIN TWO DAYS
---

Here are the initial blueprint designs:

1. **Authentication:** The authentication would be held up using oauth 2 bearer tokens taken for each session. Which would be encrypted

2. **Endpoint Based Functions:** The Initial Design proposes three categories for the tools / endpoints. 
- First is the folder and directory manipulation and searching both locally and perhaps web retrieval.
- Second would be the system monitoring like systemctl processes and vice versa.
- Thrid would include the running of system commands paired with necessary guardrails for sus commands.

3. **Accompanied by Descriptions and Prompt Details:** Currenlty it's still a debate but the inclination is towards a combined prompt for all the possible endpoints and tools

4. **An interface for monitoring actions completed by the MCP along with blocked actions:** You get the idea

5. **Lockdown Mode:** In case, a hacker or system breach happens, everything goes dark
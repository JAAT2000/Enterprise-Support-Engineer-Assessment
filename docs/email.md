# Ticket Update: Issue Resolution Summary

Hi Team,

I am pleased to inform you that I've resolved the issues you reported.  
Below is an overview of what was fixed, how you can confirm the fixes, and when they will be available in our production environment.

---

## 1. Daily API Rate Limits Not Resetting
**What happened:**  
Some users who reached their daily API request limit were blocked from making requests the next day. This was due to the system not properly resetting usage counts.

**What we did to fix it:**  
We implemented a reliable daily reset process that automatically clears usage counts at midnight (UTC) for all valid API keys. This ensures normal service resumes each day without manual resets.

**How you can verify:**  
1. Use your API key to send requests until you reach the daily limit (you will receive a “Too Many Requests” message).  
2. Wait until midnight UTC.  
3. Send another request — it should be processed normally.

---

## 2. Full API Keys Displayed in Audit Logs (GDPR Concern)
**What happened:**  
Audit logs were displaying full API keys. While access to these logs is limited, showing full keys does not align with security best practices or GDPR data-minimisation principles.

**What we did to fix it:**  
Audit logs now only display the first six characters of each API key followed by `...`. This preserves your ability to identify the relevant key without exposing the full value.  
This change brings the logs into GDPR compliance by removing unnecessary sensitive information.

**How you can verify:**  
1. Access the audit log endpoint.  
2. Check the `api_key` field — it should be masked (e.g., `key_ABC...`).  
3. Confirm that no full API keys appear anywhere in the log entries.

---

## Deployment Timeline
These fixes will be included in the next scheduled release on **08/11/2025**.  
I will notify you once the update is deployed so you can run the verification steps above.

---

Thank you for your patience and for bringing these issues to my attention.  
If you have further questions or need assistance, don't hesitate to let me know via e-mail or Slack.

Best regards,  
Jose Aleman  
SQA Engineer  
Partner Hero / Crescendo
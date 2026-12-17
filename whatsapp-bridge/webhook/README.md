# WhatsApp Cloud API webhook

This small Go service receives and acknowledges Meta WhatsApp webhook events. It does not send WhatsApp messages.

## Deploy on Render

1. Push this repository to a GitHub repository you administer.
2. In Render, create a Blueprint from that repository and select the root `render.yaml`.
3. Set `WHATSAPP_WEBHOOK_VERIFY_TOKEN` to a long random value and `META_APP_SECRET` to the App Secret from Meta for the WhatsApp-enabled app. Enter both in Render's environment settings; do not commit them.
4. After deployment, set the callback URL in Meta to `https://<your-render-service>.onrender.com/webhook`, enter the same verify token, and subscribe the app to the `messages` webhook field.
5. Check `https://<your-render-service>.onrender.com/health` returns `ok`.

The service verifies `X-Hub-Signature-256` with the Meta App Secret and acknowledges valid events without logging their contents. It does not persist or process incoming messages. Until `META_APP_SECRET` is set, it can pass Render health checks and Meta's GET verification, but returns `503` for POST events.

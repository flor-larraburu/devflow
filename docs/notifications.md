# Notificaciones

`ragit stale --notify` envía la lista de MRs obsoletas al canal definido en `stale.notify_channel`. El formato del string decide el backend.

## Slack

```yaml
stale:
  notify_channel: https://hooks.slack.com/services/T000/B000/xxxxxxxx
```

1. En Slack: *Apps → Incoming Webhooks → Add to workspace*.
2. Elige el canal destino y copia la URL.
3. Pégala tal cual en `notify_channel`.

## Microsoft Teams

```yaml
stale:
  notify_channel: https://miempresa.webhook.office.com/webhookb2/...
```

1. En Teams: canal → *Connectors → Incoming Webhook*.
2. Da un nombre y copia la URL.
3. Se envía como *MessageCard*.

## Webhook genérico

Cualquier URL `https://` que no sea Slack/Teams se envía como payload tipo Slack (JSON con `text`). Puede servir para servicios propios o herramientas que aceptan formato de Slack.

## SMTP

```yaml
stale:
  notify_channel: "smtp:smtp.miempresa.com:587:user:password:destinatario@empresa.com"
```

Formato: `smtp:host:port:user:password:to`.

- Usa autenticación PLAIN sobre el puerto indicado.
- Si `user` y `password` van vacíos (`smtp:host:25::::to`), se envía sin autenticación.
- Para varios destinatarios, sepáralos por comas: `...:to1@x,to2@x`.

## Sin canal

Si `notify_channel` está vacío, `ragit stale --notify` falla con un mensaje claro. Sin `--notify` sólo lista por stdout y no manda nada.

## Diagnóstico

```bash
ragit doctor
```

Muestra el backend detectado (`slack`, `teams`, `webhook`, `smtp`) o `none`.

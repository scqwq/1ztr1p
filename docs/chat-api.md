# Chat API

## Create a chat completion

`POST /v1/chat/completions` accepts either `application/json` or `multipart/form-data`.

### JSON

```bash
curl http://localhost:8080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{
    "model": "default",
    "messages": [
      {"role": "user", "content": "Recommend a day trip in Shanghai"}
    ]
  }'
```

JSON requests also support OpenAI-style multimodal content with `image_url`, including data URLs.

### Multipart image upload

Use multipart when the client wants to upload local image files. The `messages` field uses the same JSON array shape as the JSON API. Uploaded files must use the repeated `images` field, and the server appends them to the last `user` message in upload order.

```bash
curl http://localhost:8080/v1/chat/completions \
  -F 'model=default' \
  -F 'messages=[{"role":"user","content":"What travel details are visible in this image?"}]' \
  -F 'images=@./photo.jpg;type=image/jpeg'
```

Streaming works the same way:

```bash
curl http://localhost:8080/v1/chat/completions \
  -N \
  -F 'stream=true' \
  -F 'messages=[{"role":"user","content":"Describe this place briefly"}]' \
  -F 'images=@./photo.jpg;type=image/jpeg'
```

import manifest from "../../lib/manifest.json";

const ORIGIN = "https://archive.org/download/pixelysia-assets/";
// Cache writes are awaited, so cap the buffered object size. Assets above
// this threshold still proxy correctly, they are just not cached.
const MAX_CACHE_BYTES = 24 * 1024 * 1024;

const CONTENT_TYPES = {
  mp4: "video/mp4",
  webm: "video/webm",
  png: "image/png",
  ttf: "font/ttf"
};

const assets = Object.fromEntries(
  (manifest.assets || []).map((asset) => [asset.object.split("/").pop(), asset])
);

function contentTypeFor(file) {
  const extension = file.split(".").pop().toLowerCase();
  return CONTENT_TYPES[extension] || "application/octet-stream";
}

export async function onRequest(context) {
  const { request, params } = context;

  if (request.method !== "GET" && request.method !== "HEAD") {
    return new Response("Method Not Allowed", {
      status: 405,
      headers: { Allow: "GET, HEAD" }
    });
  }

  const raw = Array.isArray(params.path) ? params.path.join("/") : (params.path || "");
  const file = raw.split("/").pop();
  if (!assets[file]) {
    return new Response("Not Found", { status: 404 });
  }

  const range = request.headers.get("Range");
  const cacheKey = new Request(new URL(request.url).origin + new URL(request.url).pathname, { method: "GET" });
  if (request.method === "GET" && !range) {
    const cached = await caches.default.match(cacheKey);
    if (cached) {
      const hit = new Response(cached.body, {
        status: cached.status,
        statusText: cached.statusText,
        headers: new Headers(cached.headers)
      });
      hit.headers.set("X-Cache", "HIT");
      return hit;
    }
  }

  const originHeaders = new Headers();
  if (range) {
    originHeaders.set("Range", range);
  }

  const upstream = await fetch(ORIGIN + encodeURIComponent(file), {
    method: request.method,
    headers: originHeaders,
    cf: {
      cacheEverything: !range,
      cacheTtlByStatus: {
        "200-299": 31536000,
        "404": 60,
        "500-599": 0
      }
    }
  });

  if (!upstream.ok && upstream.status !== 206) {
    return new Response(`Origin returned ${upstream.status}`, {
      status: 502,
      headers: { "Retry-After": "60" }
    });
  }

  const headers = new Headers(upstream.headers);
  headers.delete("set-cookie");
  headers.set("Content-Type", contentTypeFor(file));
  headers.set("Cache-Control", range ? "no-store" : "public, max-age=31536000, immutable");
  headers.set("Accept-Ranges", "bytes");
  headers.set("Access-Control-Allow-Origin", "*");
  headers.set("X-Content-Type-Options", "nosniff");
  headers.set("X-Cache", "MISS");

  const response = new Response(upstream.body, {
    status: upstream.status,
    statusText: upstream.statusText,
    headers
  });

  if (request.method === "GET" && !range && assets[file].size <= MAX_CACHE_BYTES) {
    try {
      await caches.default.put(cacheKey, response.clone());
    } catch (error) {
      console.error("asset cache put failed", error);
    }
  }

  return response;
}

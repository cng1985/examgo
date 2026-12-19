export function client(prefix) {
  return async (op, data = {}, signal) => {
    const res = await fetch(prefix + "/" + op, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(data),
      signal,
    });
    if (!res.ok) throw Error("请求失败 " + res.status);
    const body = await res.json();
    if (!Number.isInteger(body.code) || typeof body.msg !== "string")
      throw Error("响应格式错误");
    if (body.code !== 200)
      throw Object.assign(Error(body.msg), { code: body.code });
    if ("total" in body) {
      if (
        !Array.isArray(body.data) ||
        !["page", "page_size", "total"].every((k) => Number.isInteger(body[k]))
      )
        throw Error("分页格式错误");
      return body;
    }
    return body.data;
  };
}

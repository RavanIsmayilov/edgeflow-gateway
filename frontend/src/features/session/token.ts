const KEY = "edgeflow-admin-token";

export const readToken = () => sessionStorage.getItem(KEY) ?? "";
export const saveToken = (token: string) => sessionStorage.setItem(KEY, token);

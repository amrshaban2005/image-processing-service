export function saveToken(token: string) {
  localStorage.setItem("access_token", token);
}

export function getToken() {
  return localStorage.getItem("access_token");
}

export function isAuthenticated() {
  return Boolean(getToken());
}


export function removeToken(){
    localStorage.removeItem("access_token")
}

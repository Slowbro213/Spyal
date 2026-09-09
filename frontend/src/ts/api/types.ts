export type Api_Route =
  | '/create/remote'
  | '/join'
  | '/login'
  | '/leave'
  | '/game/start'
  | '/game/vote'
  | '/game/next'
  | '/api/words';

export type HttpMethod = 'GET' | 'POST' | 'PUT' | 'DELETE' | 'PATCH';

export type FetchParams = Record<
  string,
  string | number | boolean | undefined | null
>;

export type FetchOptions = Omit<RequestInit, 'method' | 'body'> & {
  params?: FetchParams;
  headers?: Record<string, string>;
  body?: BodyInit | object;
  parseJson?: boolean;
};

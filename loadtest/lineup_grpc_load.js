import grpc from 'k6/net/grpc';
import { check, sleep } from 'k6';

const client = new grpc.Client();

client.load(['../proto'], 'lineup/lineup.proto');

export const options = {
  stages: [
    { duration: '1m', target: 50 },
    { duration: '2m', target: 200 },
    { duration: '1m', target: 0 },
  ],
};

export default function () {
  const host = __ENV.GRPC_HOST || '127.0.0.1:8080';

  client.connect(host, {
    plaintext: true,
  });

  const payload = { userId: 'user-1' };

  const res = client.invoke('fantasy.lineup.Lineup/Get', payload);

  check(res, {
    'status OK': (r) => r && r.status === grpc.StatusOK,
  });

  client.close();
  sleep(1);
}

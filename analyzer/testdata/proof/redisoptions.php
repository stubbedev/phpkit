<?php
namespace RedisOptions;
function prefixed(\Redis $redis, mixed $prefix): bool { return $redis->setOption(\Redis::OPT_PREFIX, $prefix); }
function named(\Redis $redis): bool { return $redis->setOption(\Redis::OPT_PREFIX, 'a:'); }
function relayed(\Relay\Relay $relay, object $prefix): bool { return $relay->setOption(\Relay\Relay::OPT_PREFIX, $prefix); }
function connected(\Redis $redis, int $retry): bool { return $redis->connect('127.0.0.1', 6379, 0.0, null, $retry); }

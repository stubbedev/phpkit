<?php

namespace BuiltinMethodResults;

function results(\EvStat $stat, \MessagePackUnpacker $unpacker, \Redis $redis, \RedisArray $servers, \Ds\Map $map, \ImagickDraw $draw, \EventBuffer $buffer, \EventHttpRequest $request, \BcMath\Number $number, string $text): array
{
    $offset = '0';
    $unpacker->execute($text, $offset);

    return [
        $offset,
        $stat->attr(),
        $redis->getTransferredBytes(),
        $redis->sortDescAlpha($text),
        $draw->getClipPath(),
        $draw->getFontStyle(),
        $buffer->substr(1),
        $request->getUri(),
        $redis->getPort(),
        $number->divmod(3),
        $servers->bgsave(),
        $map->jsonSerialize(),
    ];
}

function connected(\EventBuffer $buffer, \Grpc\Server $server, \Swoole\Coroutine\Http2\Client $client): array
{
    return [$buffer->read(1), $server->addHttp2Port('0.0.0.0:0'), $client->stats('missing')];
}

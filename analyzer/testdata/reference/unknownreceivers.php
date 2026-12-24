<?php
namespace Unknownreceivers;

final class Known
{
    public function consume(int $tokens): int { return $tokens; }
}

/** @param list<\Unknownreceivers\Missing|\Unknownreceivers\Absent> $both */
function both(array $both): void
{
    foreach ($both as $limiter) {
        $limiter->consume(1);
    }
}

/** @param list<\Unknownreceivers\Missing|Known> $mixed */
function mixed(array $mixed): void
{
    foreach ($mixed as $limiter) {
        $limiter->consume(1);
    }
}

final class Store
{
    public function expire(string $key): bool|self { return $this; }

    public function setEx(string $key): bool { return true; }
}

final class Handler
{
    public function __construct(private \Unknownreceivers\Missing|Store $redis) {}

    public function touch(string $key): bool
    {
        return $this->redis->expire($key);
    }

    public function put(string $key): bool
    {
        return $this->redis->setex($key);
    }
}

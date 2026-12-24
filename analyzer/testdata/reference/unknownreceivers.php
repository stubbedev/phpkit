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

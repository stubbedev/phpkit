<?php

namespace App\MissingMixin;

class Known
{
    /** @param list<string> $arguments */
    public function run(string $script, array $arguments, int $keys): string
    {
        return $script . implode('', $arguments) . $keys;
    }
}

/** @mixin Known */
abstract class Connection
{
    /** @param array<mixed> $arguments */
    public function __call(string $method, array $arguments): mixed
    {
        return [$method, $arguments];
    }
}

/** @mixin \Vendor\NotInstalled\Client */
final class Installed extends Connection
{
}

final class Inheriting extends Connection
{
}

function sent(Installed $connection): mixed
{
    return $connection->run('script', 1, 'key');
}

function sentAlong(Installed $connection, string ...$keys): mixed
{
    return $connection->run('script', count($keys), ...$keys);
}

function sentWrongly(Inheriting $connection): mixed
{
    return $connection->run('script', 1, 'key');
}

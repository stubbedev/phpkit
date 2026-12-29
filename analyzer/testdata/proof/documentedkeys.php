<?php

namespace DocumentedKeys;

final class Items
{
    public function count(): int
    {
        return 1;
    }
}

/** @param array{limit: int} $options */
function refused(array $options, Items $items): int
{
    if (!isset($options['limit'])) {
        $items->missing();
    }
    return 1;
}

/** @param array{limit: int} $options */
function late(array $options, Items $items): int
{
    if (isset($options['limit'])) {
        return 1;
    }
    $items->missing();
    return 2;
}

/** @param int $limit */
function untyped($limit, Items $items): void
{
    if (!isset($limit)) {
        $items->missing();
    }
}

/** @param array{page: array{limit: int}} $options */
function nested(array $options, Items $items): void
{
    while (!isset($options['page']['limit'])) {
        $items->missing();
    }
}

function run(\Closure $call): void
{
    try {
        $call();
    } catch (\Error $error) {
        echo $error->getMessage(), "\n";
    }
}

run(fn() => refused([], new Items()));
run(fn() => late([], new Items()));
run(fn() => untyped(null, new Items()));
run(fn() => nested([], new Items()));

// silent from here
/** @param array{limit: int} $options */
function read(array $options): int
{
    return isset($options['limit']) ? $options['limit'] : 0;
}

/** @param array{limit: int} $options */
function required(array $options): int
{
    if (!isset($options['limit'])) {
        return 0;
    }
    return $options['limit'];
}

/** @param array{limit: int} $options */
function askedAgain(array $options): int
{
    if (!isset($options['limit'])) {
        return 0;
    }
    if (!isset($options['limit'])) {
        throw new \LogicException();
    }
    return $options['limit'];
}

/** @param array{limit?: int} $options */
function optional(array $options): int
{
    if (!isset($options['limit'])) {
        return 0;
    }
    return $options['limit'];
}

function native(int $limit): int
{
    if (!isset($limit)) {
        throw new \LogicException();
    }
    return $limit;
}

<?php

namespace AddedArrays;

/** @return array<int>|false */
function loaded(string $key): array|false
{
    return $key === '' ? false : [\strlen($key)];
}

/**
 * @param array<int>|null $none
 * @param array<int>|int $some
 * @param array<int>|string[] $both
 */
function sums(?array $none, array|int $some, array $both, string $class, mixed $any): int
{
    $count = \count(['a'] + \class_uses($class));
    $count += \count(\class_implements($class) + ['a']);
    $count += \count(loaded($class) + [1]);
    $count += \count($none + [1]);
    $count += \count([1] + $some);
    $count += \count($both + [1]);
    $count += \count(($none ?? []) + [1]);
    $count += \count((loaded($class) ?: []) + [1]);
    if (\is_array($some)) {
        $count += \count($some + [1]);
    }

    return $count + \count($any + [1]);
}

function decoded(string $text): string
{
    return \trim(\base64_decode($text, true)) . \trim(\realpath($text)) . \trim(\hex2bin($text));
}

/** @param resource $stream */
function read($stream): string
{
    return \stream_get_contents($stream);
}

/**
 * @param array<string>|false $some
 * @param array<string>|false $more
 * @param array<string>|int $either
 */
function bothInDoubt(string $class, array|false $some, array|false $more, array|int $either): int
{
    $count = \count(\class_parents($class) + \class_implements($class));
    $count += \count($some + $more);
    $count += \count($some + $either);

    return $count + \count(($some ?: []) + ($more ?: []));
}

/** @param class-string $class */
function relatives(string $class): int
{
    return \count(\class_parents($class) + \class_implements($class) + [$class]);
}

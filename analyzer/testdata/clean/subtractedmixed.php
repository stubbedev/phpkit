<?php

namespace Clean\SubtractedMixed;

final class Upload {}

/**
 * @template TValue
 * @template TArgs
 * @param  TValue|\Closure(TArgs): TValue  $value
 * @param  TArgs  ...$args
 * @return TValue
 */
function value($value, ...$args)
{
    return $value instanceof \Closure ? $value(...$args) : $value;
}

/**
 * @template TValue
 * @param  array<array-key, TValue>|TValue|null  $value
 * @return array<array-key, TValue>
 */
function wrap($value): array
{
    return [];
}

/** @return array{array<mixed>, mixed} */
function fallback(mixed $default): array
{
    return [wrap($default), value($default)];
}

/**
 * @param array<mixed>|Upload $file
 * @return Upload[]|Upload
 */
function convert(array|Upload $file): array|Upload
{
    if ($file instanceof Upload) {
        return $file;
    }
    return array_map(fn ($v) => $v instanceof Upload || \is_array($v) ? convert($v) : $v, $file);
}

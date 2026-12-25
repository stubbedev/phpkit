<?php

namespace Strict\MixedLists;

final class MixedLists
{
    /** @param array<mixed> $rest */
    public function matched(mixed $value, array $rest): mixed
    {
        return match (true) {
            is_array($value) && array_is_list($value) => array_unique([...$value, ...$rest]),
            default => $rest,
        };
    }

    public function tested(mixed $value): mixed
    {
        return is_array($value) && array_is_list($value) ? array_unique($value) : null;
    }

    public function untyped(array $value): mixed
    {
        return array_is_list($value) ? array_unique($value) : null;
    }

    /** @param array<string> $value */
    public function typed(array $value): mixed
    {
        return array_is_list($value) ? array_unique($value) : null;
    }
}

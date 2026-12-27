<?php

namespace Agreed\ListPlus;

final class Parts
{
    public function first(string $given): bool
    {
        [$media, $data] = explode(',', $given, 2) + [0 => '', 1 => null];

        return str_ends_with($media, ';base64') && $data !== '';
    }

    public function second(string $given): bool
    {
        [$media, $data] = explode(',', $given, 2) + ['', null];

        return str_ends_with($media, ';base64') && str_ends_with($data, 'x');
    }

    /** @param list<string> $given */
    public function maybeEmpty(array $given): bool
    {
        [$media, $data] = $given + [null, ''];

        return str_ends_with($data, 'x') && str_ends_with($media, ';base64');
    }
}

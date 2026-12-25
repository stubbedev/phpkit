<?php

namespace CodePoints;

final class Reader
{
    public function first(string $text): int
    {
        return mb_ord($text, 'UTF-8');
    }

    public function firstOrNone(string $text): int
    {
        $point = mb_ord($text, 'UTF-8');

        return $point === false ? 0 : $point;
    }
}

<?php

namespace App\WideReturn;

function never(): ?string
{
    return 'text';
}

function both(bool $flag): ?string
{
    return $flag ? 'text' : null;
}

final class Parser
{
    public function size(string $text): int|float
    {
        return strlen($text);
    }

    private function search(string $text): int|false
    {
        return strpos($text, 'x');
    }
}

class Open
{
    public function size(string $text): int|float
    {
        return strlen($text);
    }
}

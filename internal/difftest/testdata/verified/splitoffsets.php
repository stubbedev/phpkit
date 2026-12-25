<?php

final class SplitText
{
    /** @return array<int, string> */
    public function split(string $pattern, string $text, int $flags): array
    {
        $segments = preg_split($pattern, $text, -1, $flags);

        return $segments ?: [];
    }
}

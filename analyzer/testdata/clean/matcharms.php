<?php

namespace MatchArms;

final class Labels
{
    public function label(int $count, callable $fallback): string
    {
        $label = match (true) {
            $count > 1 => $count,
            default => $fallback($count),
        };

        return $this->text($label);
    }

    private function text(string $text): string
    {
        return $text;
    }
}

<?php

namespace Checks\LambdasAtOnce;

final class Shown {}

function shown(Shown $s): int { return $s instanceof Shown ? 1 : 0; }

final class Writes
{
    public ?int $p = null;
    public ?int $q = null;

    /** @param list<int> $l */
    public function sorts(array $l): void
    {
        if ($this->p === null || $this->q === null) {
            return;
        }
        usort($l, function (int $x, int $y): int {
            $shown = shown($this->p) + shown($this->q);
            $this->p = null;
            return $shown;
        });
    }

    /** @param list<int> $l */
    public function named(array $l, string $name): void
    {
        if ($this->p === null) {
            return;
        }
        usort($l, function (int $x, int $y) use ($name): int {
            $shown = shown($this->p);
            $this->{$name} = null;
            return $shown;
        });
    }
}

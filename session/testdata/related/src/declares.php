<?php

namespace App;

class Shape
{
    public int $sides = 3;

    public function scale(float $by, int $times = 1): static { return $this; }

    public function area(): int { return 1; }

    /** @deprecated */
    public function old(): void {}

    protected function shown(): void {}

    public const string UNIT = 'cm';

    private function secret(): void {}

    final public function fixed(): void {}
}

function count_all(int ...$all): int { return \count($all); }

function count(string $text): int { return 1; }

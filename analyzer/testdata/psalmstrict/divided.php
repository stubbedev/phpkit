<?php

namespace Divided;

final class Drawn
{
    private ?int $frequency = null;
    private int $total = 10;

    public function coalesced(int $step): int
    {
        $every = $this->frequency ?? ($this->total / 10);

        return (int) ($step / $every);
    }

    public function whole(int $step): int
    {
        $every = $this->frequency ?? \intdiv($this->total, 10);

        return $step * $every;
    }

    public function joined(int $product, int $base, string $line): string
    {
        $carry = ($product - $product % $base) / $base;

        return $carry . $line;
    }

    public function joinedSum(int $left, int $right, string $line): string
    {
        $sum = $left + $right;

        return $sum . $line;
    }
}

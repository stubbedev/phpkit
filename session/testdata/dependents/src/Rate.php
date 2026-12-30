<?php

namespace App;

class Rate
{
    public const int BASE = 5;

    public int $percent = self::BASE;

    public function of(int $sum): int
    {
        return intdiv($sum * $this->percent, 100);
    }
}

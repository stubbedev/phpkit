<?php

namespace App\Services;

final class FixedClock implements Clock
{
    public function now(): int
    {
        return 1704067200;
    }
}

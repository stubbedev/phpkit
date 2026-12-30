<?php

namespace Shop;

trait Rounds
{
    use Sub\Scales;

    private function rounded(float $amount): int
    {
        return (int) round($this->scaled($amount));
    }
}

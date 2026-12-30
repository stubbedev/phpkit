<?php

namespace Shop\Sub;

trait Scales
{
    private function scaled(float $amount): float
    {
        return $amount * 100;
    }
}

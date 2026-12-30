<?php

namespace App;

use Nette\SmartObject;

/** @property-read string $total */
final class Prices
{
    use SmartObject;

    public function __construct(private float $rate)
    {
    }

    public static function create(): self
    {
        return new self(1.0);
    }

    public function getTotal(): string
    {
        return '';
    }

    public function setLogger(object $logger): void
    {
    }
}

<?php

namespace Inspect\Initialisers;

const LIMIT = 7;
const BELOW = -LIMIT;
const NOWHERE = __CLASS__;

enum Suit
{
    case Hearts;
    const NAME = __CLASS__;
}

trait Named
{
    public string $name = __CLASS__;
}

class Holder
{
    use Named;

    const POSITIVE = 3;
    const FRACTION = 1.5;
    const NEGATIVE = -self::POSITIVE;
    const NEGATIVE_FRACTION = -self::FRACTION;
    const PLUS = +self::POSITIVE;
    const TWICE = - -self::POSITIVE;
    const SUM = -self::POSITIVE + 1;
    const NUMERIC = -'5';
    const LOWEST = -PHP_INT_MAX;
    const NAME = __CLASS__;
    const METHOD = __CLASS__ . '::run';
    const MAP = [__CLASS__ => -self::POSITIVE, Suit::class => -LIMIT];

    public function run(): void
    {
        $values = [self::NEGATIVE, self::NEGATIVE_FRACTION, self::PLUS, self::TWICE, self::SUM, self::NUMERIC, BELOW];
        $lowest = self::LOWEST;
        $names = [self::NAME, self::METHOD, Suit::NAME, NOWHERE, $this->name];
        $map = self::MAP;
    }
}

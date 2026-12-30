<?php

namespace App;

class Circle extends Round
{
    const MATTER = 'y';

    protected $radius = 2.0;

    /** @inheritdoc */
    #[\Override]
    public function area(float $scale, bool $round): float { return 2; }

    private function hidden(): void {}
}

enum Suit
{
    /** The red one. */
    case Hearts;
    case Spades;
}

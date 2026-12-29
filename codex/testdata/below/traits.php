<?php

namespace Below;

trait Counted
{
    use Named;

    public function count(): int { return 0; }
}

trait Named
{
    public function __toString(): string { return ''; }
}

enum Suit
{
    use Dealt;

    case Hearts;
}

trait Dealt
{
}

$tagged = new class {
    use Named;
};

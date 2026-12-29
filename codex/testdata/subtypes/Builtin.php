<?php

namespace Subtypes;

class Refused extends \RuntimeException
{
    public function __toString(): string { return 'refused'; }
}

final class Overdue extends Refused
{
}

final class Shelf extends \ArrayObject
{
    public function getIterator(): \Iterator { return new \EmptyIterator(); }
}

trait Printed
{
    public function __toString(): string { return 'printed'; }
}

trait Stamped
{
    use Printed;
}

final class Label
{
    use Stamped;
}

enum Suit
{
    case Hearts;
}

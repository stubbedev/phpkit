<?php

namespace BareUsedTraits;

/** @template T */
trait Generic
{
    /** @var T */
    public $value;
}

/** @template T of object */
trait Bound {}

/** @template T = int */
trait Defaulted {}

/**
 * @template T
 * @template U = int
 */
trait PartlyDefaulted {}

trait Plain {}

class Bare
{
    use Generic;
}

class Several
{
    use Plain, Bound, PartlyDefaulted;
}

class Adapted
{
    use Generic {
        Generic::nothing as public;
    }
}

enum Suit
{
    use Bound;
}

trait Nested
{
    use Bound;
}

class UsesNested
{
    use Nested;
}

$anonymous = new class {
    use Generic;
};

class Stated
{
    /** @use Generic<int> */
    use Generic;
    use Plain;
    use Defaulted;
    /** @use Bound<Plain> */
    use Bound;
}

/**
 * @template T
 */
class Passed
{
    /** @use Generic<T> */
    use Generic;
}

/** @use Generic<int> */
class StatedAbove
{
    use Generic;
}

class Twice
{
    /**
     * @use Generic<int>
     */
    use Generic, Bound;
}

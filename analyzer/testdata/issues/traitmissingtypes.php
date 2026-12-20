<?php

namespace App\TraitMissingTypes;

trait Shared
{
    /** @var array */
    public $items = [];

    public function take(array $values): void
    {
    }

    public function keep(array $values): void
    {
    }
}

trait Wrapping
{
    use Shared;
}

class Overriding
{
    use Shared;

    /** @param list<int> $values */
    public function take(array $values): void
    {
    }
}

class Direct
{
    use Shared;
}

class Nested
{
    use Wrapping;
}

trait Unused
{
    public function take(array $values): void
    {
    }
}

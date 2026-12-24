<?php

namespace Sample;

trait Copied
{
    public function copy(): static
    {
        return new static();
    }

    public function read(First|Third $other): int
    {
        return $other->missing;
    }
}

class First
{
    use Copied;
}

class Second
{
    use Copied;
}

class Third
{
}

<?php

namespace App;

final class Muted extends Numbers
{
    public function getIterator(): \Traversable
    {
        return new \ArrayIterator([]);
    }

    public function values()
    {
        return new self();
    }
}

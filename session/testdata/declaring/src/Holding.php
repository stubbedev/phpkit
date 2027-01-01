<?php

namespace Shape;

class Burning
{
    public function __destruct()
    {
        echo 'burnt';
    }
}

class Stand
{
    private ?Burning $tag = null;
}

class Shelf extends Stand
{
    public int $width = 1;
}

/** @phpstan-type Kind value-of<Holding::KINDS> */
class Holding
{
    const KINDS = [1, 2];

    const DEPTH = 2;

    /** @var Kind */
    public $kind = 1;
}

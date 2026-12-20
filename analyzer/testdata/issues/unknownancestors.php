<?php

namespace App\UnknownAncestors;

class Child extends MissingParent
{
}

class Implementing implements \Countable, MissingInterface
{
    public function count(): int
    {
        return 0;
    }
}

interface Extending extends FirstMissing, SecondMissing
{
}

enum Kind implements MissingContract
{
    case One;
}

function anonymous(): object
{
    return new class extends MissingBase {
    };
}

<?php

namespace Proof\EmptyReferences;

function &nothing()
{
}

function &nothingVoid(): void
{
    return;
}

function &sometimes(bool $b)
{
    static $x = 1;
    if ($b) {
        return $x;
    }
}

function &always()
{
    static $x = 1;
    return $x;
}

function &throws()
{
    throw new \LogicException();
}

function &yields()
{
    static $x = 1;
    yield $x;
}

function &typed(): ?int
{
}

class Refs
{
    public function &nothing(bool $b)
    {
        if ($b) {
            return;
        }
        exit();
    }
}

$closure = function &() {
};
$value = function () {
};

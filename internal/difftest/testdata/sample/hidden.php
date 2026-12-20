<?php

namespace Sample;

final class Hidden
{
    private function __construct()
    {
    }
}

class Guarded
{
    protected function __construct()
    {
    }
}

final class Plain
{
}

/** @return list<object> */
function instantiate(): array
{
    return [
        new Hidden(),
        new Guarded(),
        new Plain(1),
    ];
}

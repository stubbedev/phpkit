<?php

namespace Shop;

interface Payable
{
    const TERM = 14;

    public function due(bool $strict = false): int;
}

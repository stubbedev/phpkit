<?php

namespace Shop;

interface Payable
{
    const TERM = 30;

    public function due(): int;
}

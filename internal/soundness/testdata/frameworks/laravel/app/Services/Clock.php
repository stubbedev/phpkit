<?php

namespace App\Services;

interface Clock
{
    public function now(): int;
}

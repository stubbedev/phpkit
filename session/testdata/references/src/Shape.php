<?php

namespace App;

interface Shape
{
    const UNIT = 'cm';

    public function area(): int;
}

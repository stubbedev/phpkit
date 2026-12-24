<?php
namespace Added;

use Illuminate\Database\Query\Builder;

class Mixed
{
    public function nothing(): \Closure
    {
        return fn (): int => 1;
    }
}

Builder::mixin(new Mixed);

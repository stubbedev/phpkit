<?php

namespace App;

use Illuminate\Database\Eloquent\Builder;

/** @extends Builder<Post> */
class Declaring extends Builder
{
    public function declared(string $name): mixed
    {
        return new Emptied();
    }
}

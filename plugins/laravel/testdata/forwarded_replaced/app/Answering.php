<?php

namespace App;

use Illuminate\Database\Eloquent\Builder;

/** @extends Builder<Post> */
class Answering extends Builder
{
    public function __call($method, $parameters)
    {
        return new Emptied();
    }
}

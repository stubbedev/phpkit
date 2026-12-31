<?php

namespace App;

use Illuminate\Database\Eloquent\Builder;

/** @extends Builder<Tag> */
final class TagQuery extends Builder
{
    public function named(string $name): Emptied
    {
        return new Emptied();
    }
}

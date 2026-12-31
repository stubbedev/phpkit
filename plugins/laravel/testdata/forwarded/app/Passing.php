<?php

namespace App;

use Illuminate\Database\Eloquent\Builder;

/** @extends Builder<Post> */
final class Passing extends Builder
{
    protected $passthru = ['whereemptied'];
}

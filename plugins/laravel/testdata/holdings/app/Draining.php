<?php

namespace App;

use Illuminate\Database\Eloquent\Collection as Posts;

/** @property int $total */
final class Draining
{
    public int $plain = 0;

    public ?Posts $posts = null;

    public function __get(string $name): int
    {
        $this->posts?->pop();

        return 0;
    }
}

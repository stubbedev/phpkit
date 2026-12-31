<?php

namespace App;

use Illuminate\Database\Eloquent\Model;

final class Post extends Model
{
    public string $title = 'title';

    /** @return list<self> */
    public static function rows(): array
    {
        return [new self(), new self(), new self()];
    }

    public function save(): void
    {
    }
}

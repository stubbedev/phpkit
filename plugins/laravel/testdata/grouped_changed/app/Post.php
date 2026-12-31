<?php

namespace App;

use Illuminate\Database\Eloquent\Model;

final class Post extends Model
{
    public static function booted(): void
    {
        static::retrieved(static function (Post $post): void {
            $post->author_id = [];
        });
    }
}

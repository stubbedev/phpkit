<?php
namespace App\Models;

use App\Relations\Many;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\HasMany;

class Post extends Model
{
    /** @return HasMany<Comment, $this> */
    public function comments(): HasMany
    {
        return $this->hasMany(Comment::class);
    }

    /** @return Many<Comment, $this> */
    public function replies(): Many
    {
        return $this->replies();
    }
}

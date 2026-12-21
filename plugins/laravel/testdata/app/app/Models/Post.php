<?php
namespace App\Models;

use App\Builders\PostBuilder;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;
use Illuminate\Database\Eloquent\Relations\BelongsToMany;
use Illuminate\Database\Eloquent\Relations\HasMany;

class Post extends Model
{
    public function newEloquentBuilder($query): PostBuilder
    {
        return new PostBuilder();
    }

    public function author(): BelongsTo
    {
        return $this->belongsTo(User::class);
    }

    /** @return HasMany<Note, $this> */
    public function notes(): HasMany
    {
        return $this->hasMany(Note::class);
    }

    /** @return HasMany<Comment, $this> */
    public function comments(): HasMany
    {
        return $this->hasMany(Comment::class);
    }

    public function drafts(): HasMany
    {
        return $this->hasMany(Note::class);
    }

    /** @return BelongsToMany<Tag, $this> */
    public function tags(): BelongsToMany
    {
        return $this->belongsToMany(Tag::class);
    }

    /** @return BelongsToMany<Comment, $this> */
    public function pinned(): BelongsToMany
    {
        return $this->belongsToMany(Comment::class);
    }

    /** @return HasMany<Comment, $this> */
    public function latestComments(): HasMany
    {
        return $this->hasMany(Comment::class)->latest();
    }

    public function summary(): string
    {
        return '';
    }
}

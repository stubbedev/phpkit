<?php

namespace App;

use Illuminate\Database\Eloquent\Builder;
use Illuminate\Database\Eloquent\Relations\HasMany;
use Illuminate\Database\Eloquent\Relations\Relation;

final class Provider
{
    public function boot(): void
    {
        Builder::macro('whereAdded', static fn (): Emptied => new Emptied());
        HasMany::macro('whereRelated', static fn (): Emptied => new Emptied());
        Post::resolveRelationUsing('whereResolved', static fn (Post $post): Relation => $post->tags());
    }
}

<?php

namespace App\Http;

use App\Models\Bill;
use App\Models\Note;
use Illuminate\Database\Eloquent\Builder;

/** @param Builder<Note>|Builder<Bill> $either */
function unknownToBuilders($either): void
{
    Note::query()->nothing();
    Note::query()->where('a', 1)->orderBy('a')->nothing();
    $either->nothing();
}

function knownToBuilders(): void
{
    Note::query()->whereTitle('a');
    Note::query()->pluck('id');
    Note::query()->insertGetId([]);
    Note::query()->toRawSql();
    Note::query()->when(true, fn (Builder $q) => $q->latest());
    Note::query()->withTrashed();
    $listing = Note::query();
    $listing->macro('listed', fn (Builder $builder, int $size) => $size);
    $listing->listed(1);
}

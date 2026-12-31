<?php

namespace App;

use Illuminate\Database\Query\Builder;
use Illuminate\Support\Collection;

final class Digest
{
    public function chunks(Builder $query): void
    {
        $query->chunk(10, function (Collection $rows): void {
            foreach ($rows->groupBy('author_id') as $ofChangedAsRead) {
                foreach ($ofChangedAsRead as $inChangedAsRead) {
                }
            }
        });
    }
}

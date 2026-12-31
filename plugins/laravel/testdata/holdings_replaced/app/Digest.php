<?php

namespace App;

use Illuminate\Database\Eloquent\Collection as Posts;
use Illuminate\Database\Query\Builder;
use Illuminate\Support\Collection;

final class Digest
{
    public function replaced(Numbers $numbers): void
    {
        if ($numbers->isEmpty()) {
            return;
        }
        foreach ($numbers->all() as $allOfAny) {
        }
        foreach ($numbers as $iteratedByAnother) {
        }
        foreach ($numbers->values() as $valuesOfAnother) {
        }
    }

    public function untouched(Posts $posts): void
    {
        if ($posts->isEmpty()) {
            return;
        }
        foreach ($posts->values() as $valuesOfPosts) {
        }
    }

    public function chunks(Builder $query, Narrow $narrow): void
    {
        $narrow->chunk(100, function (Collection $rows): void {
            foreach ($rows as $ofAnotherChunk) {
            }
        });
        $query->chunk(100, function (Collection $rows): void {
            foreach ($rows as $ofAnyChunk) {
            }
        });
    }
}

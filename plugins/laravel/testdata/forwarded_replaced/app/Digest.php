<?php

namespace App;

use Illuminate\Support\Collection;

final class Digest
{
    public function chunks(Answering $answering): void
    {
        $answering->whereTitle('a')->chunk(10, static function (Collection $rows): void {
            foreach ($rows as $ofAnotherCall) {
            }
        });
        Post::query()->whereTitle('a')->chunk(10, static function (Collection $rows): void {
            foreach ($rows as $ofAnyBuilder) {
            }
        });
        Post::query()->where('title', 'a')->chunk(10, static function (Collection $rows): void {
            foreach ($rows as $ofNoMagic) {
            }
        });
    }
}

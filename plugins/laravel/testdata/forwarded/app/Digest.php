<?php

namespace App;

use Illuminate\Support\Collection;

final class Digest
{
    /** @param \Illuminate\Database\Eloquent\Builder<Post> $said */
    public function chunks(Post $post, Documented $documented, $said, string $method): void
    {
        Post::query()->whereTitle('a')->chunk(10, static function (Collection $rows): void {
            foreach ($rows as $ofDynamicWhere) {
            }
        });
        Post::query()->orderBy('title')->whereTitle('a')->chunk(10, static function (Collection $rows): void {
            foreach ($rows as $ofOrderedByQuery) {
            }
        });
        Post::query()->recent()->chunk(10, static function (Collection $rows): void {
            foreach ($rows as $ofScope) {
            }
        });
        Post::query()->narrowed()->chunk(10, static function (Collection $rows): void {
            foreach ($rows as $ofVoidScope) {
            }
        });
        Post::query()->untyped()->chunk(10, static function (Collection $rows): void {
            foreach ($rows as $ofUntypedScope) {
            }
        });
        Post::query()->shared()->chunk(10, static function (Collection $rows): void {
            foreach ($rows as $ofScopeOfAnother) {
            }
        });
        Post::query()->other()->chunk(10, static function (Collection $rows): void {
            foreach ($rows as $ofScopeGivingAnother) {
            }
        });
        Post::query()->whereAdded('a')->chunk(10, static function (Collection $rows): void {
            foreach ($rows as $ofMacro) {
            }
        });
        Post::query()->restore()->chunk(10, static function (Collection $rows): void {
            foreach ($rows as $ofLocalMacro) {
            }
        });
        Post::query()->getConnection()->chunk(10, static function (Collection $rows): void {
            foreach ($rows as $ofPassedThrough) {
            }
        });
        Post::query()->whereEmptied('a')->chunk(10, static function (Collection $rows): void {
            foreach ($rows as $ofPassedThroughBelow) {
            }
        });
        Post::query()->$method()->chunk(10, static function (Collection $rows): void {
            foreach ($rows as $ofComputedName) {
            }
        });
        Post::whereTitle('a')->chunk(10, static function (Collection $rows): void {
            foreach ($rows as $statically) {
            }
        });
        Post::where('title', 'a')->chunk(10, static function (Collection $rows): void {
            foreach ($rows as $staticallyDeclared) {
            }
        });
        Post::recent()->chunk(10, static function (Collection $rows): void {
            foreach ($rows as $staticallyScoped) {
            }
        });
        Post::shared()->chunk(10, static function (Collection $rows): void {
            foreach ($rows as $staticallySharing) {
            }
        });
        Post::other()->chunk(10, static function (Collection $rows): void {
            foreach ($rows as $staticallyOther) {
            }
        });
        Post::whereResolved()->chunk(10, static function (Collection $rows): void {
            foreach ($rows as $staticallyResolved) {
            }
        });
        Post::throughTags()->chunk(10, static function (Collection $rows): void {
            foreach ($rows as $staticallyThrough) {
            }
        });
        Tag::whereTitle('a')->chunk(10, static function (Collection $rows): void {
            foreach ($rows as $staticallyOfOwnBuilder) {
            }
        });
        Tag::named('a')->chunk(10, static function (Collection $rows): void {
            foreach ($rows as $staticallyNamed) {
            }
        });
        $post->whereTitle('a')->chunk(10, static function (Collection $rows): void {
            foreach ($rows as $ofModel) {
            }
        });
        $post->tags()->chunk(10, static function (Collection $rows): void {
            foreach ($rows as $ofRelation) {
            }
        });
        $post->tags()->where('title', 'a')->chunk(10, static function (Collection $rows): void {
            foreach ($rows as $ofRelationWhere) {
            }
        });
        $post->tags()->whereTitle('a')->chunk(10, static function (Collection $rows): void {
            foreach ($rows as $ofRelationDynamicWhere) {
            }
        });
        $post->tags()->whereRelated('a')->chunk(10, static function (Collection $rows): void {
            foreach ($rows as $ofRelationMacro) {
            }
        });
        $post->tags()->shared()->chunk(10, static function (Collection $rows): void {
            foreach ($rows as $ofRelationScope) {
            }
        });
        $post->tags()->named('a')->chunk(10, static function (Collection $rows): void {
            foreach ($rows as $ofRelationNamed) {
            }
        });
        $documented->whereTagged('a')->chunk(10, static function (Collection $rows): void {
            foreach ($rows as $ofDocumentedOnly) {
            }
        });
        $documented->declared('a')->chunk(10, static function (Collection $rows): void {
            foreach ($rows as $ofDocumentedOver) {
            }
        });
        $said->whereTitle('a')->chunk(10, static function (Collection $rows): void {
            foreach ($rows as $ofSaidToBeAQuery) {
            }
        });
    }
}

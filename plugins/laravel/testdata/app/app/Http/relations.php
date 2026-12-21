<?php
namespace App\Http;

use App\Models\Comment;
use App\Models\Post;

function relations(Post $post): void
{
    $visible = $post->comments()->visible();
    $first = $post->comments()->visible()->first();
    $post->comments()->visible()->first()?->approve();
    $chunked = Comment::chunk(10, function ($comments) {
        foreach ($comments as $comment) {
            $comment->approve();
        }
    });
    $mapped = Comment::chunk(10, fn ($comments, $page) => $page);
}

/** @param list<int> $ids */
function collected(Post $post, array $ids, int $id): void
{
    $related = $post->notes()->get();
    $plainRelated = $post->comments()->get();
    $foundMany = \App\Models\Tag::query()->find($ids);
    $foundOne = \App\Models\Tag::query()->find($id);
    $findMany = \App\Models\Tag::query()->findMany($ids);
    $hydrated = \App\Models\Tag::query()->hydrate([]);
    $relatedMany = $post->notes()->findMany($ids);
    $relatedFound = $post->notes()->find($ids);
    $plainHydrated = Comment::query()->hydrate([]);
    $staticFound = \App\Models\Tag::find($ids);
    $staticHydrated = \App\Models\Tag::hydrate([]);
}

function relationProperties(Post $post): void
{
    $notes = $post->notes;
    $comments = $post->comments;
    $author = $post->author;
    $tags = $post->tags;
    $pinned = $post->pinned;
    $drafts = $post->drafts;
}

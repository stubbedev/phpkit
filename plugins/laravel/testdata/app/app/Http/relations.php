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

<?php
namespace App\Http;

use App\Models\Comment;
use App\Models\Post;

function collections(Post $post): void
{
    $comments = $post->comments;
    $rows = Comment::query()->get();
    $replies = $post->replies;
    $fetched = $post->replies()->get();
}

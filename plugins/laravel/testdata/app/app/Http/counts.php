<?php
namespace App\Http;

use App\Models\Post;

function counts(Post $post): void
{
    $comments = $post->comments_count;
    $latest = $post->latest_comments_count;
    $latestCamel = $post->latestComments_count;
    $plain = $post->summary_count;
    $missing = $post->missing_count;
}

<?php
namespace App\Http;

use App\Models\Comment;
use App\Models\User;
use Illuminate\Database\Eloquent\Builder;
use Illuminate\Support\Collection;

/** @param Builder<User> $users */
function chunks(\Illuminate\Database\Query\Builder $query, Builder $users): void
{
    $query->chunk(100, function (Collection $rows): void {
        $typedRows = $rows;
    });
    $query->chunkById(100, function ($rows): void {
        $byId = $rows;
    }, 'id', 'alias');
    $query->each(function ($row): void {
        $eachRow = $row;
    });
    $users->chunk(100, function ($rows): void {
        $userChunk = $rows;
    });
    $users->chunkByIdDesc(100, function ($rows): void {
        $userRows = $rows;
    });
    $users->each(function ($user): void {
        $eachUser = $user;
    });
    User::chunk(100, function ($rows): void {
        $staticRows = $rows;
    });
    Comment::chunk(100, function ($rows): void {
        $commentRows = $rows;
    });
    Comment::each(function ($comment): void {
        $eachComment = $comment;
    });
    $users->chunk(100, function (\Illuminate\Database\Eloquent\Collection $rows): void {
        $eloquentRows = $rows->load('posts');
    });
    $users->chunk(100, function ($rows): void {
        $loaded = $rows->load('posts');
    });
    $gotten = $users->get();
    $tags = \App\Models\Tag::query()->get();
    \App\Models\Tag::chunk(100, function ($rows): void {
        $tagRows = $rows;
    });
    $notes = \App\Models\Note::query()->get();
    \App\Models\Note::chunk(100, function ($rows): void {
        $noteRows = $rows;
    });
    $memos = \App\Models\Memo::query()->get();
    $labels = \App\Models\Label::query()->get();
    \App\Models\Label::chunk(100, function ($rows): void {
        $labelRows = $rows;
    });
    $legacies = \App\Models\Legacy::query()->get();
}

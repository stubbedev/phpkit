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
}

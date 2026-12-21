<?php
namespace App\Http;

use App\Models\Post;
use App\Models\User;

function models(User $user): void
{
    $where = User::where('email', 'x');
    $whereIn = User::whereIn('id', [1]);
    $count = User::count();
    $scope = User::active();
    $badScope = User::active('no');
    $dynamic = User::whereEmail('x');
    $first = User::where('email', 'x')->first();
    $posts = $user->posts;
    $profile = $user->profile;
    $author = (new Post())->author;
    $active = $user->active;
    $logins = $user->logins;
    $seen = $user->seen_at;
    $tags = $user->tags;
    $secret = $user->secret;
    $status = $user->status;
    $balance = $user->balance;
    $display = $user->display_name;
    $age = $user->age;
    $email = $user->email;
    $other = $user->unknown_column;
    $id = $user->id;
    $nickname = $user->nickname;
    $role = $user->role;
    $created = $user->created_at;
    $ghost = $user->ghost;
    $methodCast = $user->method_cast;
    $userID = (new Post())->user_id;
    $postPublished = (new Post())->published_at;
    $adminID = (new \App\Models\Admin())->id;
    $adminColumn = (new \App\Models\Admin())->email;
    $legacyKey = (new \App\Models\Legacy())->legacy_id;
    $legacyCreated = (new \App\Models\Legacy())->created_at;
    $legacyID = (new \App\Models\Legacy())->id;
    $legacyPayload = (new \App\Models\Legacy())->payload;
    $customColumn = (new \App\Models\Custom())->email;
    $builder = Post::query();
    $published = Post::published();
    $instance = $user->where('email', 'x');
}

function builders(User $user): void
{
    $created = \App\Models\Comment::create([]);
    $selected = User::select('a', 'b');
    $relationFirst = $user->posts()->first();
    $relationCreate = $user->posts()->create([]);
}

function enumCasts(User $user): string
{
    $label = match ($user->status) {
        null => 'none',
        \App\Enums\Status::Active => 'active',
    };
    return $label . $user->status->value;
}

function nullableEnumCast(User $user): ?string
{
    return $user->status?->value;
}

function nullableColumns(User $user, Post $post): bool
{
    return $user->logins === null || $user->seen_at === null || $post->published_at === null || $post->author === null;
}

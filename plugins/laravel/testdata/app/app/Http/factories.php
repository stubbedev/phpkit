<?php
namespace App\Http;

use App\Models\Profile;
use App\Models\User;
use Illuminate\Contracts\Routing\ResponseFactory;
use Illuminate\Http\Request;

function factories(Request $request, ResponseFactory $responses): void
{
    $one = User::factory()->create();
    $admin = User::factory()->admin()->create();
    $many = User::factory()->count(3)->create();
    $counted = User::factory(2)->create();
    $namedCount = User::factory(count: 2)->create();
    $stateOnly = User::factory(state: ['name' => 'a'])->create();
    $namedTimes = User::factory()->count(count: 3)->create();
    $route = $request->route('user')->id;
    $current = $request->route();
    $table = $responses->table([]);
    $profile = Profile::factory()->create();
    $profiles = Profile::factory(2)->create();
    $forUser = Profile::factory()->forUser()->create();
    $hasUsers = Profile::factory(2)->hasUser(3, ['name' => 'a'])->create();
    $notRelation = Profile::factory()->hasPosts();
    $untypedFactory = User::factory()->hasPosts();
}

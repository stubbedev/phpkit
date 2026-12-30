<?php

namespace App\Implicit\Uses;

use App\Implicit\Handlers\{Money, Page, Report, User, Wallet};
use Illuminate\Http\JsonResponse;
use Illuminate\Routing\ResponseFactory;
use Illuminate\Routing\Router;
use Illuminate\Support\Collection;

final class Responds
{
    /** @param Collection<int, User> $users */
    private function run(ResponseFactory $responses, Router $router, User $user, Collection $users, Report $report, Page $page, Wallet $wallet, Money $money): void
    {
        $responses->json($user);
        new JsonResponse($report);
        $responses->json(['wallet' => $wallet, 'report' => $report]);
        $responses->json($users);
        response($page);
        $responses->make($money);
        $user->toJson();
        $users->toArray();
        json_encode($users);
        $router->get('/me', fn () => $user);
    }
}

<?php

namespace App\Http;

use App\Models\Note;
use App\Models\Sheet;
use Illuminate\Database\Eloquent\Builder;
use Illuminate\Database\Eloquent\Relations\HasMany;
use Illuminate\Support\Facades\Auth;
use Illuminate\Support\Facades\Date;
use Illuminate\Support\Facades\Storage;
use Illuminate\Support\Facades\View;

function made(): void
{
    $now = now();
    $later = now('UTC')->addDay();
    $today = today();
    $byFacade = Date::now();
    $view = view('a');
    $viewed = View::make('a');
    $factory = view();
    $response = response(status: 204);
    $responses = response();
    $disk = Storage::disk('a');
}

function queried(): void
{
    $sheet = Sheet::query()->open()->findOrFail(1);
    $first = Sheet::query()->joined()->first();
    $all = Sheet::query()->get();
    $query = Sheet::query(...);
    Note::query()->with(['owner' => function (HasMany $many) {
        $many->limit(1);
    }]);
    Sheet::query()->whereIn('id', [1])->with(['notes' => fn (HasMany $many) => $many->limit(1)]);
}

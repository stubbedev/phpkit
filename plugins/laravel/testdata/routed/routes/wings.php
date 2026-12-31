<?php

use Illuminate\Support\Facades\Route;
use Store\Wing;

$floors = [
    'cellar' => ['c', 'CellarController'],
    'attic' => ['a', 'AtticController'],
];

foreach ($floors as $floor => [$slug, $controller]) {
    Route::get("/{$slug}", $controller)->name("floors.{$floor}");
}

foreach (Wing::cases() as $wing) {
    Route::get('/wing', fn () => null)->name($wing->sign() . '.open');
}

Route::get('/east', fn () => null)->name(Wing::East->door());

$style = $loud ? 'loud' : 'quiet';
Route::get('/style', fn () => null)->name($style);

Route::get('/later', fn () => null)->name('later.' . $unknown);

$step = 1;
while ($step < 4) {
    Route::get("/$step", fn () => null)->name("steps.$step");
    $step++;
}

$pages = ['front' => 1];
array_push($pages, ...$unknown);
foreach ($pages as $page => $number) {
    Route::get("/$page", fn () => null)->name("pages.$page");
}

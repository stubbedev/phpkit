<?php
namespace App\Http;

use App\Models\Review;

function scopes(): void
{
    $recent = Review::query()->recent('x');
    $popular = Review::query()->popular('x');
}

<?php

namespace App\Http;

use App\Models\Chair;
use App\Models\Lamp;
use App\Models\Stool;
use App\Models\Table;
use Illuminate\Support\Facades\Auth;

function chosen(): void
{
    $chair = Chair::factory();
    $chairs = Chair::factory()->create();
    $table = Table::factory();
    $lamp = Lamp::factory();
    $stool = Stool::factory();
    $now = now();
    $guard = Auth::guard('web');
    $user = Auth::guard('web')->user();
}

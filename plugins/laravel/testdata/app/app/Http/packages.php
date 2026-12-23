<?php

namespace App\Http;

use App\Models\Subscription;

function packages(Subscription $subscription): void
{
    $plan = $subscription->plan;
}

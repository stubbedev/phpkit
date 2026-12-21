<?php
namespace App\Http;

use App\Facades\Clock;
use App\Facades\Mail;
use App\Facades\Unbound;

function facades(): void
{
    $now = Clock::now();
    $sent = Mail::send('a');
    $host = Mail::host();
    Mail::queue('a');
    $unknown = Unbound::anything();
    $frozen = \App\Facades\FrozenClock::now();
}

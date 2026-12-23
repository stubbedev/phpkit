<?php

namespace App\Http;

use App\Models\Bill;

function reads(Bill $bill): void
{
    $key = $bill->id;
    $reference = $bill->reference;
}

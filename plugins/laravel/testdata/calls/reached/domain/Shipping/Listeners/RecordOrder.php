<?php

namespace Domain\Shipping\Listeners;

use App\Events\OrderSaved;

class RecordOrder
{
    public function handle(OrderSaved $event): void
    {
    }
}

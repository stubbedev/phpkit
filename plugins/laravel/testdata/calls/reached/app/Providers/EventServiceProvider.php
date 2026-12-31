<?php

namespace App\Providers;

use App\Events\OrderLost;
use App\Events\OrderPaid;
use App\Listeners\Charge;
use App\Listeners\Mourn;
use App\Models\Customer;
use App\Models\Order;
use App\Observers\CustomerObserver;
use App\Observers\OrderObserver;
use Illuminate\Foundation\Support\Providers\EventServiceProvider as ServiceProvider;

class EventServiceProvider extends ServiceProvider
{
    protected $listen = [
        'eloquent.deleted: App\Models\Order' => [Mourn::class],
    ];

    public function register(): void
    {
        $this->listen[OrderPaid::class] = [Charge::class];
        $this->listen[OrderLost::class] = $this->listen[OrderPaid::class];
    }

    public function boot(): void
    {
        Order::observe(OrderObserver::class);
        Customer::observe(CustomerObserver::class);
    }
}

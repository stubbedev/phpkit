<?php

namespace App\Uses;

use App\Events\OrderLost;
use App\Events\OrderPacked;
use App\Events\OrderPaid;
use App\Http\Resources\OrderCollection;
use App\Http\Resources\OrderResource;
use App\Models\Order;
use App\Services\Archive;
use Illuminate\Http\Resources\Json\AnonymousResourceCollection;

final class Orders
{
    public function events(Order $order): void
    {
        $order->save();
        $order->delete();
        $order->ship();
        event(new OrderPacked());
        event(new OrderPaid());
        event(new OrderLost());
    }

    public function shown(Order $order, OrderCollection $orders, AnonymousResourceCollection $any): void
    {
        json_encode(['order' => OrderResource::make($order)]);
        json_encode($orders);
        json_encode($any);
        $order->toResource();
    }

    public function open($unknown): void
    {
        $unknown->toJson();
        throw $unknown;
    }

    public function others(Archive $archive, Order $order): void
    {
        \Facades\App\Services\Report::run();
        dump([$archive]);
        echo $order->customer;
    }
}

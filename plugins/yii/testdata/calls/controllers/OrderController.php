<?php

namespace app\controllers;

use app\models\Order;
use yii\web\Controller;

final class OrderController extends Controller
{
    public function actionView(Order $order): string
    {
        $order->on('paid', [$this, 'onPaid']);
        $order->trigger('paid');
        Order::find()->with('customer.orders');

        return $order->title;
    }

    public function onPaid(): void
    {
    }
}

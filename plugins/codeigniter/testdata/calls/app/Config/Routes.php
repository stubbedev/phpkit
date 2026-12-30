<?php

use App\Models\OrderModel;
use CodeIgniter\Events\Events;

/** @var \CodeIgniter\Router\RouteCollectionInterface $routes */
$routes->get('orders/(:num)', 'Orders::show/$1');
$routes->resource('photos');
Events::on('paid', [OrderModel::class, 'onPaid']);

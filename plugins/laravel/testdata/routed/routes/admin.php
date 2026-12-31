<?php

$router->get('/', fn () => null)->name('index');
$router->group(['as' => 'reports.'], function ($router) {
    $router->get('/reports', fn () => null)->name('list');
});

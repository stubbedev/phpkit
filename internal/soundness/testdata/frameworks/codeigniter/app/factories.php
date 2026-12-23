<?php

namespace App;

use App\Models\RowModel;
use CodeIgniter\Config\Factories;
use CodeIgniter\Config\Services;

function factories(): void
{
    $model = model('RowModel');
    $named = model(RowModel::class);
    $fresh = model(RowModel::class, false);
    $absent = model('AbsentModel');
    $config = config('App');
    $cache = config(\Config\Cache::class);
    $absentConfig = config('Absent');
    $factory = Factories::get('config', 'App');
    $url = $config->baseURL;
}

function services(): void
{
    $request = service('request');
    $response = service('response');
    $validation = service('validation');
    $single = single_service('validation');
    $absent = service('absent');
    $router = Services::router();
    $logger = Services::logger();
    $session = service('cache');
}

function requests(): void
{
    $request = Services::incomingrequest();
    $all = $request->getGet();
    $page = $request->getGet('page');
    $pages = $request->getGet(['page', 'other']);
    $post = $request->getPost('a');
    $either = $request->getPostGet('a');
    $cookie = $request->getCookie('a');
    $time = $request->getServer('REQUEST_TIME');
    $exact = $request->getServer('REQUEST_TIME_FLOAT');
    $arguments = $request->getServer('argv');
    $argumentCount = $request->getServer('argc');
    $server = $request->getServer();
    $script = $request->getServer('SCRIPT_NAME');
    $servers = $request->getServer(['argc']);
    $method = $request->getMethod();
}

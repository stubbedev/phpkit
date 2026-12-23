<?php

namespace App;

use App\Controller\ArticlesController;
use Cake\Http\ServerRequest;
use Cake\View\View;

function controllers(): void
{
    $controller = new ArticlesController(new ServerRequest());
    $controller->index();
}

function views(): void
{
    $view = new View();
    $html = $view->loadHelper('Html');
    $form = $view->Form;
    $url = $view->Url;
}

<?php

namespace App\Controller;

use Cake\Controller\Controller;

class ArticlesController extends Controller
{
    public function index(): void
    {
        $table = $this->Articles;
        $default = $this->fetchTable();
        $people = $this->fetchTable('People');
        $flash = $this->loadComponent('Flash');
        $same = $this->Flash;
        $article = $this->Articles->get(1);
        $request = $this->getRequest();
        $response = $this->getResponse();
        $query = $request->getQuery('page');
        $view = $this->viewBuilder();
    }
}

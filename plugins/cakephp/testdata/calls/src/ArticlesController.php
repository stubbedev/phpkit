<?php

namespace App;

use Cake\Controller\Controller;
use Cake\Event\Event;

final class ArticlesController extends Controller
{
    public function __construct(private ArticlesTable $articles, private Letters $letters)
    {
    }

    public function viewAll(Article $article): string
    {
        $this->articles->find('published');
        $this->letters->send('welcome');
        new Event('Article.viewed');

        return $article->full_title;
    }

    private function helper(): void
    {
    }
}

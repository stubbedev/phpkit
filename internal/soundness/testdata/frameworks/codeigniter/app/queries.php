<?php

namespace App;

use App\Models\ArticleModel;
use App\Models\CastModel;
use App\Models\ObjectModel;
use App\Models\RowModel;

function arrays(): void
{
    $model = new RowModel();
    $row = $model->find(1);
    $second = $model->find('2');
    $absent = $model->find(99);
    $several = $model->find([1, 2]);
    $all = $model->findAll();
    $every = $model->find();
    $first = $model->first();
    $filtered = $model->where('id', 1)->first();
    $limited = $model->findAll(1);
    $partial = $model->select('id')->find(1);
    $partials = $model->select('id, title AS heading')->findAll();
    $joined = $model->join('articles b', 'b.id = articles.id')->select('b.id AS other')->first();
    $object = $model->asObject()->find(1);
    $objects = $model->asObject()->findAll();
    $entity = $model->asObject(Entities\Article::class)->first();
    $column = $model->findColumn('title');
    $count = $model->countAllResults();
}

function objects(): void
{
    $model = new ObjectModel();
    $row = $model->find(1);
    $all = $model->findAll();
    $array = $model->asArray()->find(1);
    $arrays = $model->asArray()->where('id', 1)->findAll();
    $partial = $model->select('title')->first();
    $title = $row?->title;
}

function casts(): void
{
    $model = new CastModel();
    $row = $model->find(1);
    $second = $model->find(2);
    $all = $model->findAll();
    $first = $model->first();
}

function entities(): void
{
    $model = new ArticleModel();
    $array = $model->asArray()->first();
    $all = $model->findAll();
    foreach ([1, 2] as $id) {
        $article = $model->find($id);
        if ($article === null) {
            return;
        }
        $key = $article->id;
        $title = $article->title;
        $heading = $article->heading;
        $body = $article->body;
        $published = $article->published;
        $rating = $article->rating;
        $score = $article->score;
        $options = $article->options;
        $flags = $article->flags;
        $labels = $article->labels;
        $website = $article->website;
        $created = $article->created_at;
        $printed = $article->printed_at;
        $upper = $article->upper;
        $changed = $article->hasChanged();
        $raw = $article->toArray();
    }
}

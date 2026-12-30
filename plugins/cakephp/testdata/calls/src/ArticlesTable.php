<?php

namespace App;

use Cake\ORM\Table;

final class ArticlesTable extends Table
{
    public function findPublished(object $query): object
    {
        return $query;
    }

    public function beforeSave(object $event): void
    {
    }
}

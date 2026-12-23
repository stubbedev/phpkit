<?php

namespace App\Model\Table;

use Cake\ORM\Query\SelectQuery;
use Cake\ORM\Table;

class ArticlesTable extends Table
{
    public function initialize(array $config): void
    {
        $this->addBehavior('Timestamp');
        $this->addBehavior('Sluggable');
        $this->belongsTo('People');
        $this->hasMany('Remarks');
        $this->hasOne('Lead', ['className' => 'Remarks']);
        $this->belongsToMany('Tags')->setProperty('labels');
    }

    public function findPublished(SelectQuery $query): SelectQuery
    {
        return $query->where(['published' => true]);
    }

    public function associated(): void
    {
        $people = $this->People;
        $remarks = $this->Remarks;
        $lead = $this->Lead;
        $tags = $this->Tags;
        $target = $this->People->getTarget();
        $peopleQuery = $this->People->find();
        $person = $this->People->get(1);
        $remarkQuery = $this->Remarks->find();
        $nested = $this->People->Articles;
        $slug = $this->slug('Hello');
        $fresh = $this->newEmptyEntity();
        $touched = $this->touch($fresh);
    }
}

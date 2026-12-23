<?php

namespace App;

use App\Model\Entity\Article;
use App\Model\Table\ArticlesTable;
use Cake\Datasource\FactoryLocator;
use Cake\ORM\Locator\LocatorAwareTrait;
use Cake\ORM\TableRegistry;

final class Library
{
    use LocatorAwareTrait;

    public function tables(): void
    {
        $people = $this->fetchTable('People');
        $remarks = $this->fetchTable('Remarks');
        $located = $this->getTableLocator()->get('Tags');
        $registry = TableRegistry::getTableLocator()->get('Articles');
        $remark = $remarks->get(1);
        $person = $people->get(1);
        $tag = $located->get(1);
    }

    public function finds(string $title): void
    {
        $articles = $this->fetchTable('Articles');
        $query = $articles->find();
        $published = $articles->find('published');
        $first = $query->first();
        $firstOrFail = $published->firstOrFail();
        $all = $articles->find()->all();
        $list = $articles->find()->toArray();
        $count = $articles->find()->count();
        $filtered = $articles->find()->where(['title' => $title])->orderBy(['id' => 'DESC'])->limit(1);
        $one = $filtered->first();
        $rows = $articles->find()->disableHydration()->toArray();
        $row = $articles->find()->disableHydration()->first();
        $keyed = $articles->find('list')->toArray();
        $byTitle = $articles->findByTitle($title);
        $allByTitle = $articles->findAllByTitle($title);
        $exists = $articles->exists(['title' => $title]);
        $selected = $articles->find()->select(['id'])->all()->first();
        $mapped = $articles->find()->all()->map(fn (Article $article): string => $article->title)->toList();
        foreach ($articles->find() as $key => $each) {
            $title = $each->title;
        }
    }

    public function writes(): void
    {
        $articles = $this->fetchTable('Articles');
        $empty = $articles->newEmptyEntity();
        $entity = $articles->newEntity(['title' => 'x']);
        $many = $articles->newEntities([['title' => 'x']]);
        $loaded = $articles->get(1);
        $patched = $articles->patchEntity($loaded, ['title' => 'One']);
        $saved = $articles->save($loaded);
        $orFail = $articles->saveOrFail($loaded);
        $created = $articles->findOrCreate(['title' => 'One']);
        $deleted = $articles->delete($articles->newEmptyEntity());
        $behaviors = $articles->behaviors();
        $schema = $articles->getSchema();
        $table = $articles->getTable();
    }
}

function columns(int $second): void
{
    $articles = TableRegistry::getTableLocator()->get('Articles');
    foreach ([1, 2] as $id) {
        $article = $articles->get($id, contain: ['People', 'Remarks', 'Lead', 'Tags']);
        $key = $article->id;
        $title = $article->title;
        $body = $article->body;
        $published = $article->published;
        $rating = $article->rating;
        $score = $article->score;
        $options = $article->options;
        $created = $article->created;
        $printed = $article->printed_on;
        $opens = $article->opens_at;
        $personId = $article->person_id;
        $person = $article->person;
        $remarks = $article->remarks;
        $lead = $article->lead;
        $labels = $article->labels;
        $upper = $article->title_upper;
        $words = $article->words;
        $got = $article->get('title');
        $array = $article->toArray();
        $dirty = $article->isDirty();
        foreach ($remarks as $remark) {
            $text = $remark->text;
        }
    }
}

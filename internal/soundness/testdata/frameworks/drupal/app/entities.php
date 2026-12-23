<?php

namespace App;

use Drupal\node\Entity\Node;
use Drupal\node\Entity\NodeType;
use Drupal\user\Entity\User;

function storages(): void
{
    $manager = \Drupal::entityTypeManager();
    $nodes = $manager->getStorage('node');
    $types = $manager->getStorage('node_type');
    $users = $manager->getStorage('user');
    $node = $nodes->load(1);
    $absent = $nodes->load(99);
    $unchanged = $nodes->loadUnchanged(1);
    $all = $nodes->loadMultiple();
    $some = $nodes->loadMultiple([1, 2]);
    $published = $nodes->loadByProperties(['status' => 1]);
    $fresh = $nodes->create(['type' => 'page', 'title' => 'x']);
    $revision = $nodes->loadRevision(1);
    $type = $types->load('page');
    $allTypes = $types->loadMultiple();
    $freshType = $types->create(['type' => 'x', 'name' => 'X']);
    $user = $users->load(1);
    $access = $manager->getAccessControlHandler('node');
    $view = $manager->getViewBuilder('node');
    $list = $manager->getListBuilder('node');
}

function queries(): void
{
    $nodes = \Drupal::entityTypeManager()->getStorage('node');
    $query = $nodes->getQuery();
    $ids = $nodes->getQuery()->accessCheck(false)->condition('status', 1)->execute();
    $sorted = $nodes->getQuery()->accessCheck(false)->sort('nid')->range(0, 1)->execute();
    $count = $nodes->getQuery()->accessCheck(false)->count()->execute();
    $entityQuery = \Drupal::entityQuery('node');
    $entityIds = \Drupal::entityQuery('node')->accessCheck(false)->execute();
    $entityCount = \Drupal::entityQuery('node')->accessCheck(false)->count()->execute();
    $typeIds = \Drupal::entityQuery('node_type')->execute();
    $typeCount = \Drupal::entityQuery('node_type')->count()->execute();
}

function fields(): void
{
    $node = Node::load(1);
    if ($node === null) {
        return;
    }
    $title = $node->get('title');
    $property = $node->title;
    $value = $node->title->value;
    $first = $node->get('title')->first();
    $label = $node->label();
    $id = $node->id();
    $bundle = $node->bundle();
    $type = $node->getEntityTypeId();
    $owner = $node->getOwner();
    $ownerId = $node->getOwnerId();
    $created = $node->getCreatedTime();
    $changed = $node->getChangedTime();
    $revised = $node->getRevisionCreationTime();
    $reviser = $node->getRevisionUserId();
    $published = $node->isPublished();
    $referenced = $node->get('uid')->entity;
    $all = Node::loadMultiple([1, 2]);
    $made = Node::create(['type' => 'page', 'title' => 'y']);
    $nodeType = NodeType::load('page');
    $user = User::load(1);
    $name = $user?->getAccountName();
    $login = $user?->getLastLoginTime();
    $access = $user?->getLastAccessedTime();
}

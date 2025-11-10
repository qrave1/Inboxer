import { useEffect, useState } from 'react';
import { Card, Text, Badge, ActionIcon, Group, ScrollArea, Button, Menu, LoadingOverlay, Collapse, TextInput, Modal } from '@mantine/core';
import { IconCategory, IconRefresh, IconChevronDown, IconChevronUp, IconEdit, IconTrash, IconCheck, IconBell } from '@tabler/icons-react';
import { useMediaQuery } from '@mantine/hooks';
import { notifications } from '@mantine/notifications';
import { useDisclosure } from '@mantine/hooks';
import type { InboxItem } from '../types';
import { inboxApi } from '../api/client';
import { getTelegramUserId } from '../utils/telegram';
import { formatError } from '../utils/errorFormatter';
import { DateTimePicker } from '@mantine/dates';

interface ItemCardProps {
  item: InboxItem;
  onCategoryChange: (itemId: string, newCategory: string) => void;
  onEdit: (item: InboxItem) => void;
  onDelete: (itemId: string) => void;
  onComplete: (itemId: string) => void;
  onRemindAtChange: (itemId: string, newRemindAt: Date) => void;
}

function ItemCard({ item, onCategoryChange, onEdit, onDelete, onComplete, onRemindAtChange }: ItemCardProps) {
  const categories = ['inbox', 'important', 'health', 'meeting', 'shopping', 'work', 'programming', 'pet-projects', 'misc'];
  const categoryColors: Record<string, string> = {
    inbox: 'gray',
    health: 'red',
    meeting: 'blue',
    shopping: 'green',
    important: 'orange',
    work: 'cyan',
    programming: 'indigo',
    'pet-projects': 'pink',
    misc: 'violet',
  };

  const categoryNames: Record<string, string> = {
    inbox: 'Inbox',
    health: 'Здоровье',
    meeting: 'Встречи',
    shopping: 'Покупки',
    important: 'Важно',
    work: 'Работа',
    programming: 'Программирование',
    'pet-projects': 'Пет-проекты',
    misc: 'Всякое',
  };

  return (
    <Card shadow="sm" padding="sm" radius="md" withBorder mb="xs" style={{ cursor: 'pointer' }}>
      <Text size="xs" c="dimmed" mb="xs">
        {new Date(item.created_at).toLocaleString('ru-RU', {
          day: '2-digit',
          month: '2-digit',
          hour: '2-digit',
          minute: '2-digit',
        })}
      </Text>
      <Text size="sm" mb="xs" style={{ wordBreak: 'break-word' }}>
        {item.text}
      </Text>
      <Group justify="space-between" align="center" wrap="nowrap">
        <Badge color={categoryColors[item.category] || 'gray'} variant="light" size="sm">
          {categoryNames[item.category] || item.category}
        </Badge>
        <Group gap="xs">
          <Menu shadow="md" width={300}>
            <Menu.Target>
              <ActionIcon variant="subtle" color="blue" size="sm">
                <IconBell size={16} />
              </ActionIcon>
            </Menu.Target>
            <Menu.Dropdown>
              <DateTimePicker
                value={item.remind_at ? new Date(item.remind_at) : null}
                onChange={(value) => {
                    if (value) {
                        onRemindAtChange(item.id, new Date(value))
                    }
                }}
                label="Напомнить в"
              />
            </Menu.Dropdown>
          </Menu>
          <Menu shadow="md" width={200}>
            <Menu.Target>
              <ActionIcon variant="subtle" color="blue" size="sm">
                <IconCategory size={16} />
              </ActionIcon>
            </Menu.Target>
            <Menu.Dropdown>
              <Menu.Label>Изменить категорию</Menu.Label>
              {categories.map((category) => (
                <Menu.Item
                  key={category}
                  onClick={() => onCategoryChange(item.id, category)}
                  disabled={item.category === category}
                >
                  {categoryNames[category]}
                </Menu.Item>
              ))}
              <Menu.Divider />
              <Menu.Item
                leftSection={<IconEdit size={14} />}
                onClick={() => onEdit(item)}
              >
                Редактировать
              </Menu.Item>
              {item.status !== 'done' && (
                <Menu.Item
                  leftSection={<IconCheck size={14} />}
                  onClick={() => onComplete(item.id)}
                  color="green"
                >
                  Выполнить
                </Menu.Item>
              )}
              <Menu.Item
                leftSection={<IconTrash size={14} />}
                onClick={() => onDelete(item.id)}
                color="red"
              >
                Удалить
              </Menu.Item>
            </Menu.Dropdown>
          </Menu>
        </Group>
      </Group>
    </Card>
  );
}

interface ColumnProps {
  title: string;
  items: InboxItem[];
  onCategoryChange: (itemId: string, newCategory: string) => void;
  onEdit: (item: InboxItem) => void;
  onDelete: (itemId: string) => void;
  onComplete: (itemId: string) => void;
  onRemindAtChange: (itemId: string, newRemindAt: Date) => void;
  color?: string;
  category: string;
  isExpanded: boolean;
  onToggle: () => void;
}

function Column({ title, items, onCategoryChange, onEdit, onDelete, onComplete, onRemindAtChange, color = 'blue', isMobile, category, isExpanded, onToggle }: ColumnProps & { isMobile: boolean }) {
  const isEmpty = items.length === 0;

  return (
    <div style={{ minWidth: isMobile ? '100%' : '280px', maxWidth: '100%', flex: '1 1 auto', width: '100%' }}>
      <Card shadow="sm" padding="md" radius="md" withBorder style={{ height: isMobile ? 'auto' : '100%', display: 'flex', flexDirection: 'column' }}>
        <Group mb="md" wrap="nowrap" style={{ cursor: category === 'inbox' ? 'default' : 'pointer' }} onClick={category === 'inbox' ? undefined : onToggle}>
          <Badge color={color} size="lg" variant="light">
            {title}
          </Badge>
          <Badge variant="light" color="gray">
            {items.length}
          </Badge>
          {category !== 'inbox' && (
            <ActionIcon
              variant="subtle"
              color="gray"
              size="sm"
              style={{ marginLeft: 'auto' }}
              onClick={(e) => {
                e.stopPropagation();
                onToggle();
              }}
            >
              {isExpanded ? <IconChevronUp size={16} /> : <IconChevronDown size={16} />}
            </ActionIcon>
          )}
        </Group>
        <Collapse in={isExpanded}>
          <ScrollArea style={{ flex: 1, minHeight: isMobile ? '400px' : 'calc(100vh - 200px)' }} type="auto">
            {isEmpty ? (
              <Text c="dimmed" size="sm" ta="center" py="xl">
                Пусто
              </Text>
            ) : (
              items.map((item) => (
                <ItemCard 
                  key={item.id} 
                  item={item} 
                  onCategoryChange={onCategoryChange}
                  onEdit={onEdit}
                  onDelete={onDelete}
                  onComplete={onComplete}
                  onRemindAtChange={onRemindAtChange}
                />
              ))
            )}
          </ScrollArea>
        </Collapse>
      </Card>
    </div>
  );
}

export function InboxBoard() {
  const [items, setItems] = useState<InboxItem[]>([]);
  const [loading, setLoading] = useState(true);
  const isMobile = useMediaQuery('(max-width: 768px)');
  const [expandedCategories, setExpandedCategories] = useState<Set<string>>(new Set(['inbox']));

  const toggleCategory = (category: string) => {
    // Inbox всегда должен быть открыт
    if (category === 'inbox') {
      return;
    }
    setExpandedCategories((prev) => {
      const next = new Set(prev);
      if (next.has(category)) {
        next.delete(category);
      } else {
        next.add(category);
      }
      return next;
    });
  };

  const loadItems = async () => {
    try {
      setLoading(true);
      const userId = getTelegramUserId();
      
      if (!userId) {
        notifications.show({
          title: 'Ошибка',
          message: 'User ID не доступен. Убедитесь, что вы открыли приложение через Telegram Web App.',
          color: 'red',
        });
        return;
      }
      const data = await inboxApi.listItems(userId, 100);
      setItems(data);
    } catch (err) {
      notifications.show({
        title: 'Ошибка загрузки',
        message: formatError(err),
        color: 'red',
      });
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    // Ждем инициализации Telegram перед загрузкой данных
    const checkAndLoad = () => {
      const userId = getTelegramUserId();
      if (userId) {
        loadItems();
      } else {
        // Пробуем еще раз через небольшую задержку
        setTimeout(checkAndLoad, 100);
      }
    };
    
    // Небольшая задержка для гарантии готовности Telegram
    const timeoutId = setTimeout(checkAndLoad, 200);
    
    return () => clearTimeout(timeoutId);
  }, []);

  const handleCategoryChange = async (itemId: string, newCategory: string) => {
    try {
      const userId = getTelegramUserId();
      if (!userId) {
        notifications.show({
          title: 'Ошибка',
          message: 'User ID не доступен',
          color: 'red',
        });
        return;
      }
      await inboxApi.updateCategory(itemId, newCategory, userId);
      await loadItems();
      notifications.show({
        title: 'Успешно',
        message: 'Категория изменена',
        color: 'green',
      });
    } catch (err) {
      notifications.show({
        title: 'Ошибка',
        message: formatError(err),
        color: 'red',
      });
    }
  };

  const handleRemindAtChange = async (itemId: string, newRemindAt: Date) => {
    try {
        const userId = getTelegramUserId();
        if (!userId) {
            notifications.show({
                title: 'Ошибка',
                message: 'User ID не доступен',
                color: 'red',
            });
            return;
        }
        await inboxApi.updateRemindAt(itemId, newRemindAt, userId);
        await loadItems();
        notifications.show({
            title: 'Успешно',
            message: 'Время напоминания изменено',
            color: 'green',
        });
    } catch (err) {
        notifications.show({
            title: 'Ошибка',
            message: formatError(err),
            color: 'red',
        });
    }
};

  const [editingItem, setEditingItem] = useState<InboxItem | null>(null);
  const [editText, setEditText] = useState('');
  const [opened, { open, close }] = useDisclosure(false);

  const categoryColors: Record<string, string> = {
    inbox: 'gray',
    health: 'red',
    meeting: 'blue',
    shopping: 'green',
    important: 'orange',
    work: 'cyan',
    programming: 'indigo',
    'pet-projects': 'pink',
    misc: 'violet',
  };

  const categories = ['inbox', 'important', 'health', 'meeting', 'shopping', 'work', 'programming', 'pet-projects', 'misc'];
  const categoryNames: Record<string, string> = {
    inbox: 'Inbox',
    health: 'Здоровье',
    meeting: 'Встречи',
    shopping: 'Покупки',
    important: 'Важно',
    work: 'Работа',
    programming: 'Программирование',
    'pet-projects': 'Пет-проекты',
    misc: 'Всякое',
  };

  const handleEdit = (item: InboxItem) => {
    setEditingItem(item);
    setEditText(item.text);
    open();
  };

  const handleSaveEdit = async () => {
    if (!editingItem) return;
    
    try {
      const userId = getTelegramUserId();
      if (!userId) {
        notifications.show({
          title: 'Ошибка',
          message: 'User ID не доступен',
          color: 'red',
        });
        return;
      }
      await inboxApi.updateText(editingItem.id, editText, userId);
      await loadItems();
      close();
      setEditingItem(null);
      notifications.show({
        title: 'Успешно',
        message: 'Событие обновлено',
        color: 'green',
      });
    } catch (err) {
      notifications.show({
        title: 'Ошибка',
        message: formatError(err),
        color: 'red',
      });
    }
  };

  const handleDelete = async (itemId: string) => {
    if (!confirm('Вы уверены, что хотите удалить это событие?')) {
      return;
    }
    
    try {
      const userId = getTelegramUserId();
      if (!userId) {
        notifications.show({
          title: 'Ошибка',
          message: 'User ID не доступен',
          color: 'red',
        });
        return;
      }
      await inboxApi.deleteItem(itemId, userId);
      await loadItems();
      notifications.show({
        title: 'Успешно',
        message: 'Событие удалено',
        color: 'green',
      });
    } catch (err) {
      notifications.show({
        title: 'Ошибка',
        message: formatError(err),
        color: 'red',
      });
    }
  };

  const handleComplete = async (itemId: string) => {
    try {
      const userId = getTelegramUserId();
      if (!userId) {
        notifications.show({
          title: 'Ошибка',
          message: 'User ID не доступен',
          color: 'red',
        });
        return;
      }
      await inboxApi.updateStatus(itemId, 'done', userId);
      await loadItems();
      notifications.show({
        title: 'Успешно',
        message: 'Задача выполнена',
        color: 'green',
      });
    } catch (err) {
      notifications.show({
        title: 'Ошибка',
        message: formatError(err),
        color: 'red',
      });
    }
  };

  const itemsByCategory = categories.reduce((acc, category) => {
    acc[category] = items.filter((item) => item.category === category && item.status !== 'done');
    return acc;
  }, {} as Record<string, InboxItem[]>);

  const doneItems = items.filter((item) => item.status === 'done');

  return (
    <div style={{ position: 'relative', height: '100vh', overflow: 'hidden' }}>
      <LoadingOverlay visible={loading} />

      <div
        style={{
          display: 'flex',
          gap: '12px',
          padding: '12px',
          height: '100%',
          overflowX: isMobile ? 'hidden' : 'auto',
          overflowY: isMobile ? 'auto' : 'hidden',
          backgroundColor: 'var(--mantine-color-dark-8)',
          flexDirection: isMobile ? 'column' : 'row',
        }}
      >
        {categories.map((category) => (
          <Column
            key={category}
            category={category}
            title={categoryNames[category]}
            items={itemsByCategory[category] || []}
            onCategoryChange={handleCategoryChange}
            onEdit={handleEdit}
            onDelete={handleDelete}
            onComplete={handleComplete}
            onRemindAtChange={handleRemindAtChange}
            color={categoryColors[category]}
            isMobile={isMobile}
            isExpanded={expandedCategories.has(category)}
            onToggle={() => toggleCategory(category)}
          />
        ))}
        
        {/* Колонка выполненных задач */}
        {doneItems.length > 0 && (
          <Column
            category="done"
            title="Выполнено"
            items={doneItems}
            onCategoryChange={handleCategoryChange}
            onEdit={handleEdit}
            onDelete={handleDelete}
            onComplete={handleComplete}
            onRemindAtChange={handleRemindAtChange}
            color="gray"
            isMobile={isMobile}
            isExpanded={expandedCategories.has('done')}
            onToggle={() => toggleCategory('done')}
          />
        )}
      </div>
      
      <Group gap="xs" style={{ position: 'fixed', bottom: '20px', right: '20px', zIndex: 1000 }}>
        <Button
          onClick={loadItems}
          leftSection={<IconRefresh size={16} />}
          loading={loading}
        >
          Обновить
        </Button>
      </Group>

      <Modal opened={opened} onClose={close} title="Редактировать событие" centered>
        <TextInput
          label="Текст события"
          value={editText}
          onChange={(e) => setEditText(e.currentTarget.value)}
          mb="md"
        />
        <Group justify="flex-end">
          <Button variant="subtle" onClick={close}>
            Отмена
          </Button>
          <Button onClick={handleSaveEdit}>
            Сохранить
          </Button>
        </Group>
      </Modal>
    </div>
  );
}

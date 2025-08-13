package matcher

type stack[T any] struct {
	items []T
}

func (s *stack[T]) push(item T) {
	s.items = append(s.items, item)
}

func (s *stack[T]) isEmpty() bool {
	return len(s.items) == 0
}

func (s *stack[T]) pop() T {
	item := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return item
}

type deque[T any] struct {
	items []*T
}

func (d *deque[T]) pushFront(item *T) {
	d.items = append([]*T{item}, d.items...)
}

func (d *deque[T]) isEmpty() bool {
	return len(d.items) == 0
}

func (d *deque[T]) popFront() *T {
	if d.isEmpty() {
		return nil
	}
	item := d.items[0]
	d.items = d.items[1:]
	return item
}

func (d *deque[T]) pushBack(item *T) {
	d.items = append(d.items, item)
}

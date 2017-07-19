from common import request_entity

master = 'foo'
builder = 'bar'
build_num = 123
step = 'baz'
test = 'test'

new = request_entity.Request.create_request(
    master, builder, build_num, step, test)

print new.master_name
print new.builder_name
print new.build_number
print new.step_name
print new.test_name
print new.swarming_id
print new.status

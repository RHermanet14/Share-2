CC = g++
CFLAGS = --std=c++17 -Wall -pedantic -Werror -g -Wno-unused-variable
DEPS = 
OBJECTS = 
PROGRAM = server

.PHONY: all clean lint

all: $(PROGRAM)

%.o: %.cpp $(DEPS)
	$(CC) $(CFLAGS) -c $<

server: server.o $(OBJECTS)
	$(CC) $(CFLAGS) -o $@ $^ -lws2_32 -lgdi32

clean:
	rm *.o $(PROGRAM)
#include <stdlib.h>
#include <string.h>
#include <stdio.h>

void f__realloc (char ** v__str1, int* v__len1, char * v__str2, int v__len2) {
  if (*v__len1 != v__len2) {
    char *_tmp_realloc = (char *) realloc(*v__str1, v__len2 * sizeof(char) + 1);
    if (_tmp_realloc == NULL) {       fprintf(stderr, "ERROR OOM: Out of memory, string could not be resized.\n");       exit(1);     }
    *v__str1 = _tmp_realloc;
    *v__len1 = v__len2;
  }
  memcpy(*v__str1, v__str2, v__len2+1);
}

void f_print (char * v__str) {
  printf("%s\n", v__str);
}

void f_put (char * v__str) {
  printf("%s", v__str);
}

char *v_me; // ./test.bk:1
int len_v_me = 5; // ./test.bk:1
void f_hardcodedGreeter (char * v_name) { // ./test.bk:8
  char *v_greeting; // hardcodedGreeter:1 // ./test.bk:8
  int len_v_greeting = 5; // hardcodedGreeter:1 // ./test.bk:8
  v_greeting = strdup("Hello"); // hardcodedGreeter:1 // ./test.bk:8
  if (v_greeting == NULL) {    fprintf(stderr, "ERROR OOM: Out of memory, string \"Hello\" could not be duplicated into v_greeting.\n");     exit(1);  } // hardcodedGreeter:1 // ./test.bk:8
   // hardcodedGreeter:2 // ./test.bk:8
        printf("%s %s!\n", v_greeting, v_name); // hardcodedGreeter:2 // ./test.bk:8
      f_print("Greeted"); // hardcodedGreeter:3 // ./test.bk:8
  free(v_greeting); // ./test.bk:8
} // ./test.bk:8
 // ./test.bk:8

int main() {
  v_me = strdup("Alice"); // ./test.bk:1
  if (v_me == NULL) {    fprintf(stderr, "ERROR OOM: Out of memory, string \"Alice\" could not be duplicated into v_me.\n");     exit(1);  } // ./test.bk:1
  f_hardcodedGreeter(v_me); // ./test.bk:11
  f__realloc(&v_me, &len_v_me, "Bob", 3); // ./test.bk:13
  f_hardcodedGreeter(v_me); // ./test.bk:13
  free(v_me);
}

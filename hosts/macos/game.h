/* What the shared macOS host (trilogy/hosts/macos of the Pinball Fantasies
   repository) needs to know about the app with all three games. */
#ifndef PF_GAME_H
#define PF_GAME_H
#define PF_GAME_NAME "Pinball Trilogy"
/* The refresh of most screens of Dreams and Illusions; Fantasies runs at 71. */
#define PF_GAME_HZ 70.086
#define PF_GAME_WINDOW_WIDTH 960
#define PF_GAME_WINDOW_HEIGHT 720
/* From cmd/ptengine: it depends on the game that plays. */
extern int pt_logical_height(int width,int height);
#define PF_GAME_LOGICAL_HEIGHT(w,h) pt_logical_height((w),(h))
/* Tab, Caps Lock, Shift and Ctrl; the launcher keeps them from the games that
   do not know them. */
#define PF_GAME_TAB_KEY 15
#define PF_GAME_MODIFIER_KEYS 1
#endif

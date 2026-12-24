#import <AppKit/AppKit.h>
#import "storage.h"

// From cmd/ptengine.
extern int pt_launcher_fullscreen(char *state);
extern int pt_launcher_save_fullscreen(char *state, int on);

// The launcher imports the games itself, so there is only the folder for
// everything to prepare. The engine does not look at data.
BOOL pf_storage_prepare(NSString **data,NSString **state,NSError **error) {
    NSFileManager *fm=NSFileManager.defaultManager;
    NSURL *base=[fm URLForDirectory:NSApplicationSupportDirectory inDomain:NSUserDomainMask
                    appropriateForURL:nil create:YES error:error];
    if (!base) return NO;
    *state=[base.path stringByAppendingPathComponent:@"Pinball Trilogy"];
    *data=*state;
    return [fm createDirectoryAtPath:*state withIntermediateDirectories:YES
                          attributes:@{NSFilePosixPermissions:@0700} error:error];
}
NSString *pf_launcher_directory(void) {
    const char *value=getenv("RECOMPLAUNCHER_DATA");
    return value && *value ? [NSString stringWithUTF8String:value] : nil;
}
BOOL pf_storage_prepare_launcher(NSString *root,NSString *source,NSString *resources,
                                 NSString **data,NSString **state,NSError **error) {
    (void)source; (void)resources; (void)error;
    *data=*state=root;
    return YES;
}
BOOL pf_launcher_fullscreen(NSString *state,BOOL *fullscreen) {
    int on=pt_launcher_fullscreen((char *)state.fileSystemRepresentation);
    if (on<0) return NO;
    *fullscreen=on!=0;
    return YES;
}
BOOL pf_launcher_save_fullscreen(NSString *state,BOOL fullscreen) {
    return pt_launcher_save_fullscreen((char *)state.fileSystemRepresentation,fullscreen)!=0;
}

// Called on a thread of the engine's while the main thread goes on. The panel
// takes the focus, so the host suspends the launcher until it closes.
char *pt_pick(char *title) {
    __block char *chosen=NULL;
    NSString *message=[NSString stringWithUTF8String:title];
    dispatch_sync(dispatch_get_main_queue(),^{
        NSOpenPanel *panel=[NSOpenPanel openPanel];
        panel.canChooseDirectories=YES; panel.canChooseFiles=YES; panel.allowsMultipleSelection=NO;
        panel.message=message;
        panel.prompt=@"Choose";
        if ([panel runModal]==NSModalResponseOK) chosen=strdup(panel.URL.path.fileSystemRepresentation);
    });
    return chosen;
}

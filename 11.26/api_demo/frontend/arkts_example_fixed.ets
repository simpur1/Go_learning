// ==================== ArkTS 前端调用API完整示例 ====================
// 文件位置：entry/src/main/ets/pages/Index.ets

import http from '@ohos.net.http';

// ==================== 使用class定义类型（ArkTS要求） ====================
class UserInfo {
  id: number = 0
  username: string = ''
  email: string = ''
  created_at: string = ''
}

class UserListData {
  users: UserInfo[] = []
  total: number = 0
}

class ApiResponseData {
  code: number = 0
  message: string = ''
  data: Object = new Object()
}

class CreateUserData {
  username: string = ''
  email: string = ''
}

class UpdateUserData {
  username: string = ''
  email: string = ''
}

@Entry
@Component
struct Index {
  @State message: string = 'API调用示例';
  @State userList: string = '';
  @State selectedUser: string = '';

  // ==================== API配置 ====================
  // 注意：真机测试时需要改成电脑的局域网IP
  private baseURL: string = 'http://192.168.1.100:8080';

  // ==================== 1. GET 获取用户列表 ====================
  async getUserList() {
    try {
      let httpRequest = http.createHttp();
      let response = await httpRequest.request(
        `${this.baseURL}/api/users`,
        {
          method: http.RequestMethod.GET,
          header: {
            'Content-Type': 'application/json'
          }
        }
      );

      if (response.responseCode === 200) {
        let resultStr = response.result as string;
        let result: ApiResponseData = JSON.parse(resultStr) as ApiResponseData;
        this.message = '获取成功';
        this.userList = JSON.stringify(result.data, null, 2);
        console.info('[成功] 用户列表:', this.userList);
      } else {
        this.message = `请求失败: ${response.responseCode}`;
      }

      httpRequest.destroy();
    } catch (error) {
      let err = error as Error;
      this.message = `错误: ${err.message}`;
      console.error('[错误]', error);
    }
  }

  // ==================== 2. GET 获取单个用户 ====================
  async getUserById(userId: number) {
    try {
      let httpRequest = http.createHttp();
      let response = await httpRequest.request(
        `${this.baseURL}/api/users/${userId}`,
        {
          method: http.RequestMethod.GET,
          header: {
            'Content-Type': 'application/json'
          }
        }
      );

      if (response.responseCode === 200) {
        let resultStr = response.result as string;
        let result: ApiResponseData = JSON.parse(resultStr) as ApiResponseData;
        this.message = '获取成功';
        this.selectedUser = JSON.stringify(result.data, null, 2);
        console.info('[成功] 用户信息:', this.selectedUser);
      } else if (response.responseCode === 404) {
        this.message = '用户不存在';
      } else {
        this.message = `请求失败: ${response.responseCode}`;
      }

      httpRequest.destroy();
    } catch (error) {
      let err = error as Error;
      this.message = `错误: ${err.message}`;
      console.error('[错误]', error);
    }
  }

  // ==================== 3. POST 创建新用户 ====================
  async createUser(username: string, email: string) {
    try {
      let httpRequest = http.createHttp();
      let newUser = new CreateUserData();
      newUser.username = username;
      newUser.email = email;

      let response = await httpRequest.request(
        `${this.baseURL}/api/users/create`,
        {
          method: http.RequestMethod.POST,
          header: {
            'Content-Type': 'application/json'
          },
          extraData: JSON.stringify(newUser)
        }
      );

      if (response.responseCode === 200) {
        let resultStr = response.result as string;
        let result: ApiResponseData = JSON.parse(resultStr) as ApiResponseData;
        this.message = '创建成功';
        this.selectedUser = JSON.stringify(result.data, null, 2);
        console.info('[成功] 创建用户:', this.selectedUser);
        
        // 创建成功后刷新列表
        this.getUserList();
      } else if (response.responseCode === 400) {
        this.message = '参数错误';
      } else {
        this.message = `创建失败: ${response.responseCode}`;
      }

      httpRequest.destroy();
    } catch (error) {
      let err = error as Error;
      this.message = `错误: ${err.message}`;
      console.error('[错误]', error);
    }
  }

  // ==================== 4. PUT 更新用户 ====================
  async updateUser(userId: number, username: string, email: string) {
    try {
      let httpRequest = http.createHttp();
      let updateData = new UpdateUserData();
      updateData.username = username;
      updateData.email = email;

      let response = await httpRequest.request(
        `${this.baseURL}/api/users/${userId}`,
        {
          method: http.RequestMethod.PUT,
          header: {
            'Content-Type': 'application/json'
          },
          extraData: JSON.stringify(updateData)
        }
      );

      if (response.responseCode === 200) {
        let resultStr = response.result as string;
        let result: ApiResponseData = JSON.parse(resultStr) as ApiResponseData;
        this.message = '更新成功';
        this.selectedUser = JSON.stringify(result.data, null, 2);
        console.info('[成功] 更新用户:', this.selectedUser);
        
        // 更新成功后刷新列表
        this.getUserList();
      } else if (response.responseCode === 404) {
        this.message = '用户不存在';
      } else {
        this.message = `更新失败: ${response.responseCode}`;
      }

      httpRequest.destroy();
    } catch (error) {
      let err = error as Error;
      this.message = `错误: ${err.message}`;
      console.error('[错误]', error);
    }
  }

  // ==================== 5. DELETE 删除用户 ====================
  async deleteUser(userId: number) {
    try {
      let httpRequest = http.createHttp();
      let response = await httpRequest.request(
        `${this.baseURL}/api/users/${userId}`,
        {
          method: http.RequestMethod.DELETE,
          header: {
            'Content-Type': 'application/json'
          }
        }
      );

      if (response.responseCode === 200) {
        this.message = '删除成功';
        this.selectedUser = '';
        console.info('[成功] 删除用户ID:', userId);
        
        // 删除成功后刷新列表
        this.getUserList();
      } else if (response.responseCode === 404) {
        this.message = '用户不存在';
      } else {
        this.message = `删除失败: ${response.responseCode}`;
      }

      httpRequest.destroy();
    } catch (error) {
      let err = error as Error;
      this.message = `错误: ${err.message}`;
      console.error('[错误]', error);
    }
  }

  // ==================== UI界面 ====================
  build() {
    Scroll() {
      Column() {
        // 标题
        Text('API 调用示例')
          .fontSize(28)
          .fontWeight(FontWeight.Bold)
          .margin({ bottom: 20 })

        // 状态消息
        Text(this.message)
          .fontSize(16)
          .fontColor('#333')
          .margin({ bottom: 20 })
          .padding(10)
          .backgroundColor('#f0f0f0')
          .borderRadius(8)
          .width('100%')

        // 按钮组
        Button('1. 获取用户列表')
          .width('100%')
          .margin({ bottom: 10 })
          .onClick(() => {
            this.getUserList();
          })

        Button('2. 获取用户1的信息')
          .width('100%')
          .margin({ bottom: 10 })
          .onClick(() => {
            this.getUserById(1);
          })

        Button('3. 创建新用户')
          .width('100%')
          .margin({ bottom: 10 })
          .onClick(() => {
            this.createUser('wangwu', 'wangwu@example.com');
          })

        Button('4. 更新用户1')
          .width('100%')
          .margin({ bottom: 10 })
          .onClick(() => {
            this.updateUser(1, 'zhangsan_new', 'zhangsan_new@example.com');
          })

        Button('5. 删除用户2')
          .width('100%')
          .margin({ bottom: 20 })
          .backgroundColor('#ff4444')
          .onClick(() => {
            this.deleteUser(2);
          })

        // 用户列表显示
        if (this.userList) {
          Text('用户列表：')
            .fontSize(18)
            .fontWeight(FontWeight.Bold)
            .margin({ top: 20, bottom: 10 })
            .alignSelf(ItemAlign.Start)

          Text(this.userList)
            .fontSize(14)
            .fontColor('#666')
            .padding(10)
            .backgroundColor('#f5f5f5')
            .borderRadius(8)
            .width('100%')
        }

        // 选中的用户显示
        if (this.selectedUser) {
          Text('选中的用户：')
            .fontSize(18)
            .fontWeight(FontWeight.Bold)
            .margin({ top: 20, bottom: 10 })
            .alignSelf(ItemAlign.Start)

          Text(this.selectedUser)
            .fontSize(14)
            .fontColor('#666')
            .padding(10)
            .backgroundColor('#e8f5e9')
            .borderRadius(8)
            .width('100%')
        }
      }
      .width('100%')
      .padding(20)
    }
    .width('100%')
    .height('100%')
  }
}
